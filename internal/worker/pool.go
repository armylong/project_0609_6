package worker

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type WorkerPool struct {
	store     *store.Store
	workers   []*Worker
	taskQueue chan *WorkItem
	wg        sync.WaitGroup
	stopCh    chan struct{}
	running   int32
}

type Worker struct {
	ID         int
	Name       string
	Status     string
	CurrentTask string
	TasksDone  int64
	StartedAt  time.Time
	LastActive time.Time
}

type WorkItem struct {
	TaskID   int64
	TaskName string
	Command  string
	Args     string
	Timeout  int
	Retries  int
	RetryDelay int
}

func NewWorkerPool(s *store.Store, workerCount int) *WorkerPool {
	if workerCount <= 0 {
		workerCount = 4
	}

	pool := &WorkerPool{
		store:     s,
		taskQueue: make(chan *WorkItem, 100),
		stopCh:    make(chan struct{}),
	}

	for i := 0; i < workerCount; i++ {
		pool.workers = append(pool.workers, &Worker{
			ID:        i + 1,
			Name:      fmt.Sprintf("worker-%d", i+1),
			Status:    "idle",
			StartedAt: time.Now(),
		})
	}

	return pool
}

func (p *WorkerPool) Start() {
	if !atomic.CompareAndSwapInt32(&p.running, 0, 1) {
		return
	}

	for _, w := range p.workers {
		p.wg.Add(1)
		go p.runWorker(w)
	}

	log.Printf("工作池启动, %d个工作线程", len(p.workers))
}

func (p *WorkerPool) Stop() {
	if !atomic.CompareAndSwapInt32(&p.running, 1, 0) {
		return
	}

	close(p.stopCh)
	p.wg.Wait()
	log.Println("工作池已停止")
}

func (p *WorkerPool) Submit(item *WorkItem) bool {
	select {
	case p.taskQueue <- item:
		return true
	default:
		log.Printf("任务队列已满, 无法提交任务: %s", item.TaskName)
		return false
	}
}

func (p *WorkerPool) QueueSize() int {
	return len(p.taskQueue)
}

func (p *WorkerPool) WorkerStatuses() []*model.WorkerStatus {
	statuses := make([]*model.WorkerStatus, len(p.workers))
	for i, w := range p.workers {
		statuses[i] = &model.WorkerStatus{
			ID:          int64(w.ID),
			Name:        w.Name,
			Status:      w.Status,
			CurrentTask: w.CurrentTask,
			TasksDone:   w.TasksDone,
			StartedAt:   w.StartedAt,
			LastActive:  w.LastActive,
		}
	}
	return statuses
}

func (p *WorkerPool) runWorker(w *Worker) {
	defer p.wg.Done()

	for {
		select {
		case <-p.stopCh:
			w.Status = "stopped"
			return
		case item := <-p.taskQueue:
			w.Status = "busy"
			w.CurrentTask = item.TaskName
			w.LastActive = time.Now()

			p.executeWorkItem(w, item)

			w.TasksDone++
			w.Status = "idle"
			w.CurrentTask = ""
			w.LastActive = time.Now()
		}
	}
}

func (p *WorkerPool) executeWorkItem(w *Worker, item *WorkItem) {
	exec := &model.Execution{
		TaskID:   item.TaskID,
		TaskName: item.TaskName,
		Status:   "running",
	}

	execID, err := p.store.SaveExecution(exec)
	if err != nil {
		log.Printf("保存执行记录失败: %v", err)
		return
	}
	exec.ID = execID

	startTime := time.Now()
	exec.StartedAt = startTime.Format("2006-01-02 15:04:05")

	var lastErr error
	for attempt := 0; attempt <= item.Retries; attempt++ {
		if attempt > 0 {
			log.Printf("任务 %s 第%d次重试", item.TaskName, attempt)
			time.Sleep(time.Duration(item.RetryDelay) * time.Second)
		}

		exec.RetryCount = attempt

		result := p.runCommand(item.Command, item.Args, item.Timeout)
		if result.Success {
			exec.Status = "success"
			exec.Output = result.Output
			exec.ExitCode = result.ExitCode
			break
		}

		lastErr = result.Error
		exec.Output = result.Output
		exec.Error = result.Error.Error()
		exec.ExitCode = result.ExitCode

		if attempt == item.Retries {
			exec.Status = "failed"
		}
	}

	endTime := time.Now()
	exec.EndedAt = endTime.Format("2006-01-02 15:04:05")
	exec.Duration = endTime.Sub(startTime).Milliseconds()

	p.store.UpdateExecution(exec)

	task, _ := p.store.FindTaskByID(item.TaskID)
	if task != nil {
		task.LastRunAt = exec.StartedAt
		task.LastResult = exec.Status
		p.store.UpdateTask(task)
	}
}

type CommandResult struct {
	Success  bool
	Output   string
	Error    error
	ExitCode int
}

func (p *WorkerPool) runCommand(command, args string, timeout int) CommandResult {
	return CommandResult{
		Success:  true,
		Output:   "执行完成",
		ExitCode: 0,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
