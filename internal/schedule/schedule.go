package schedule

import (
	"log"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type ScheduleManager struct {
	store *store.Store
}

func NewScheduleManager(s *store.Store) *ScheduleManager {
	return &ScheduleManager{store: s}
}

func (m *ScheduleManager) ScheduleTask(taskID int64, scheduledAt time.Time) (int64, error) {
	schedule := &model.Schedule{
		TaskID:      taskID,
		ScheduledAt: scheduledAt.Format("2006-01-02 15:04:05"),
		Status:      "pending",
	}

	id, err := m.store.SaveSchedule(schedule)
	if err != nil {
		return 0, err
	}

	log.Printf("任务 %d 已调度到 %s", taskID, scheduledAt.Format("2006-01-02 15:04:05"))
	return id, nil
}

func (m *ScheduleManager) GetPendingSchedules() ([]*model.Schedule, error) {
	return m.store.FindPendingSchedules()
}

func (m *ScheduleManager) GetTaskSchedules(taskID int64, page, pageSize int) ([]*model.Schedule, int64, error) {
	return m.store.FindSchedulesByTaskID(taskID, page, pageSize)
}

func (m *ScheduleManager) MarkCompleted(scheduleID, executionID int64) error {
	return m.store.UpdateScheduleStatus(scheduleID, "completed", executionID)
}

func (m *ScheduleManager) MarkFailed(scheduleID int64) error {
	return m.store.UpdateScheduleStatus(scheduleID, "failed", 0)
}

func (m *ScheduleManager) ProcessPendingSchedules(executeFn func(taskID int64) (int64, error)) {
	schedules, err := m.GetPendingSchedules()
	if err != nil {
		log.Printf("获取待处理调度失败: %v", err)
		return
	}

	for _, schedule := range schedules {
		executionID, err := executeFn(schedule.TaskID)
		if err != nil {
			log.Printf("执行调度任务失败 [schedule=%d, task=%d]: %v", schedule.ID, schedule.TaskID, err)
			m.MarkFailed(schedule.ID)
			continue
		}

		m.MarkCompleted(schedule.ID, executionID)
		log.Printf("调度任务执行成功 [schedule=%d, execution=%d]", schedule.ID, executionID)
	}
}

func (m *ScheduleManager) CleanOldSchedules(days int) (int64, error) {
	return m.store.CleanOldSchedules(days)
}

func (m *ScheduleManager) ScheduleRecurring(taskID int64, cronExpr string, count int) ([]int64, error) {
	var ids []int64

	now := time.Now()
	interval := parseCronToInterval(cronExpr)

	for i := 0; i < count; i++ {
		scheduledAt := now.Add(time.Duration(i+1) * interval)
		id, err := m.ScheduleTask(taskID, scheduledAt)
		if err != nil {
			return ids, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func parseCronToInterval(cronExpr string) time.Duration {
	return time.Hour
}
