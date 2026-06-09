package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/schedule"
	"cron-scheduler_zzl/internal/store"
)

type ScheduleHandler struct {
	manager *schedule.ScheduleManager
}

func NewScheduleHandler(s *store.Store) *ScheduleHandler {
	return &ScheduleHandler{
		manager: schedule.NewScheduleManager(s),
	}
}

func (h *ScheduleHandler) ScheduleTask(c *gin.Context) {
	var req struct {
		TaskID      int64  `json:"task_id" binding:"required"`
		ScheduledAt string `json:"scheduled_at" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := h.manager.ScheduleTask(req.TaskID, parseTime(req.ScheduledAt))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": map[string]interface{}{"schedule_id": id}})
}

func (h *ScheduleHandler) GetPendingSchedules(c *gin.Context) {
	schedules, err := h.manager.GetPendingSchedules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": schedules})
}

func (h *ScheduleHandler) GetTaskSchedules(c *gin.Context) {
	taskID, _ := strconv.ParseInt(c.Param("task_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	schedules, total, err := h.manager.GetTaskSchedules(taskID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": schedules, "total": total, "page": page, "page_size": pageSize})
}

func (h *ScheduleHandler) CleanOldSchedules(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	count, err := h.manager.CleanOldSchedules(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "清理完成", "deleted_count": count})
}

func (h *ScheduleHandler) ScheduleRecurring(c *gin.Context) {
	var req struct {
		TaskID   int64  `json:"task_id" binding:"required"`
		CronExpr string `json:"cron_expr" binding:"required"`
		Count    int    `json:"count"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Count <= 0 {
		req.Count = 10
	}

	ids, err := h.manager.ScheduleRecurring(req.TaskID, req.CronExpr, req.Count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": map[string]interface{}{"schedule_ids": ids, "count": len(ids)}})
}
