package scheduler

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"

	"cron-scheduler_zzl/internal/executor"
	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type Scheduler struct {
	store    *store.Store
	executor *executor.Executor
	cron     *cron.Cron
	entryMap map[int64]cron.EntryID
	mu       sync.Mutex
	running  bool
}

func NewScheduler(store *store.Store, executor *executor.Executor) *Scheduler {
	return &Scheduler{
		store:    store,
		executor: executor,
		cron:     cron.New(cron.WithSeconds()),
		entryMap: make(map[int64]cron.EntryID),
	}
}

func (s *Scheduler) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}

	tasks, err := s.store.FindActiveTasks()
	if err != nil {
		return err
	}

	for _, task := range tasks {
		if err := s.addTask(task); err != nil {
			log.Printf("添加任务 %s 失败: %v", task.Name, err)
			continue
		}
		log.Printf("已注册任务: %s (%s)", task.Name, task.CronExpr)
	}

	s.cron.Start()
	s.running = true
	log.Printf("调度器已启动，共注册 %d 个任务", len(tasks))

	return nil
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	ctx := s.cron.Stop()
	<-ctx.Done()
	s.running = false
	s.entryMap = make(map[int64]cron.EntryID)

	log.Println("调度器已停止")
}

func (s *Scheduler) GetStatus() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := "stopped"
	if s.running {
		status = "running"
	}

	return map[string]interface{}{
		"status":       status,
		"task_count":   len(s.entryMap),
		"running":      s.running,
	}
}

func (s *Scheduler) AddTask(task *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.addTask(task)
}

func (s *Scheduler) RemoveTask(taskID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entryID, ok := s.entryMap[taskID]; ok {
		s.cron.Remove(entryID)
		delete(s.entryMap, taskID)
		log.Printf("已移除任务: ID=%d", taskID)
	}
}

func (s *Scheduler) UpdateTask(task *model.Task) error {
	s.RemoveTask(task.ID)
	if task.IsActive() {
		return s.AddTask(task)
	}
	return nil
}

func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Scheduler) GetRegisteredTasks() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	var ids []int64
	for id := range s.entryMap {
		ids = append(ids, id)
	}
	return ids
}

func (s *Scheduler) addTask(task *model.Task) error {
	entryID, err := s.cron.AddFunc(task.CronExpr, func() {
		log.Printf("触发任务: %s (ID=%d)", task.Name, task.ID)
		s.executor.Execute(context.Background(), task)
	})
	if err != nil {
		return err
	}

	s.entryMap[task.ID] = entryID

	nextRun := s.cron.Entry(entryID).Next
	task.NextRunAt = &nextRun
	s.store.UpdateTask(task)

	return nil
}

func (s *Scheduler) RefreshSchedules() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for taskID, entryID := range s.entryMap {
		entry := s.cron.Entry(entryID)
		task, err := s.store.FindTaskByID(taskID)
		if err != nil || task == nil {
			continue
		}
		nextRun := entry.Next
		task.NextRunAt = &nextRun
		s.store.UpdateTask(task)
	}

	return nil
}

func (s *Scheduler) RunHealthCheck() {
	tasks, err := s.store.FindActiveTasks()
	if err != nil {
		return
	}

	for _, task := range tasks {
		if task.LastRunAt != nil {
			sinceLastRun := time.Since(*task.LastRunAt)
			if sinceLastRun > 24*time.Hour && task.LastResult == "success" {
				s.store.SaveTaskLog(model.NewTaskLog(task.ID, task.Name, "warn",
					"任务超过24小时未执行"))
			}
		}
	}
}
