package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/query"
	"cron-scheduler_zzl/internal/scheduler"
)

type BatchHandler struct {
	taskCmd   *command.TaskCommand
	taskQuery *query.TaskQuery
	sched     *scheduler.Scheduler
}

func NewBatchHandler(taskCmd *command.TaskCommand, taskQuery *query.TaskQuery, sched *scheduler.Scheduler) *BatchHandler {
	return &BatchHandler{
		taskCmd:   taskCmd,
		taskQuery: taskQuery,
		sched:     sched,
	}
}

func (h *BatchHandler) BatchPauseTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	for _, id := range req.IDs {
		if err := h.taskCmd.PauseTask(id); err == nil {
			h.sched.RemoveTask(id)
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "批量暂停完成",
		"success_count": successCount,
		"total":         len(req.IDs),
	})
}

func (h *BatchHandler) BatchResumeTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	for _, id := range req.IDs {
		if err := h.taskCmd.ResumeTask(id); err == nil {
			task, _ := h.taskQuery.GetTask(id)
			if task != nil {
				h.sched.AddTask(task)
			}
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "批量恢复完成",
		"success_count": successCount,
		"total":         len(req.IDs),
	})
}

func (h *BatchHandler) BatchDeleteTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	for _, id := range req.IDs {
		if err := h.taskCmd.DeleteTask(id); err == nil {
			h.sched.RemoveTask(id)
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "批量删除完成",
		"success_count": successCount,
		"total":         len(req.IDs),
	})
}

func (h *BatchHandler) BatchTriggerTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	for _, id := range req.IDs {
		if _, err := h.taskCmd.TriggerTask(id); err == nil {
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "批量触发完成",
		"success_count": successCount,
		"total":         len(req.IDs),
	})
}

func (h *BatchHandler) BatchMoveGroup(c *gin.Context) {
	var req struct {
		IDs   []int64 `json:"ids" binding:"required"`
		Group string  `json:"group" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	for _, id := range req.IDs {
		task, err := h.taskQuery.GetTask(id)
		if err != nil || task == nil {
			continue
		}
		_, err = h.taskCmd.UpdateTask(id, "", "", "", "", "", req.Group, "", 0, 0, 0)
		if err == nil {
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "批量移动完成",
		"success_count": successCount,
		"total":         len(req.IDs),
	})
}

func (h *BatchHandler) BatchAddTags(c *gin.Context) {
	var req struct {
		IDs  []int64 `json:"ids" binding:"required"`
		Tags string  `json:"tags" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	for _, id := range req.IDs {
		task, err := h.taskQuery.GetTask(id)
		if err != nil || task == nil {
			continue
		}
		newTags := task.Tags
		if newTags != "" {
			newTags += ","
		}
		newTags += req.Tags
		_, err = h.taskCmd.UpdateTask(id, "", "", "", "", "", "", newTags, 0, 0, 0)
		if err == nil {
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "批量添加标签完成",
		"success_count": successCount,
		"total":         len(req.IDs),
	})
}

func (h *BatchHandler) GetTaskByID(id int64) (interface{}, error) {
	return h.taskQuery.GetTask(id)
}

func parseIntOrDefault(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
