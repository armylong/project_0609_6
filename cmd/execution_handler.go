package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/query"
)

type ExecutionHandler struct {
	taskCmd   *command.TaskCommand
	taskQuery *query.TaskQuery
}

func NewExecutionHandler(taskCmd *command.TaskCommand, taskQuery *query.TaskQuery) *ExecutionHandler {
	return &ExecutionHandler{
		taskCmd:   taskCmd,
		taskQuery: taskQuery,
	}
}

func (h *ExecutionHandler) ListExecutions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	taskIDStr := c.Query("task_id")
	if taskIDStr != "" {
		taskID, _ := strconv.ParseInt(taskIDStr, 10, 64)
		executions, total, err := h.taskQuery.ListExecutionsByTask(taskID, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": executions, "total": total, "page": page, "page_size": pageSize})
		return
	}

	status := c.Query("status")
	if status != "" {
		executions, total, err := h.taskQuery.ListExecutionsByStatus(model.ExecutionStatus(status), page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": executions, "total": total, "page": page, "page_size": pageSize})
		return
	}

	executions, total, err := h.taskQuery.ListAllExecutions(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": executions, "total": total, "page": page, "page_size": pageSize,
	})
}

func (h *ExecutionHandler) GetExecution(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	exec, err := h.taskQuery.GetExecution(id)
	if err != nil || exec == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "执行记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": exec})
}

func (h *ExecutionHandler) CancelExecution(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.CancelExecution(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "执行已取消"})
}

func (h *ExecutionHandler) GetRunningExecutions(c *gin.Context) {
	executions, err := h.taskQuery.ListRunningExecutions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": executions})
}

func (h *ExecutionHandler) CleanExecutions(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	count, err := h.taskCmd.CleanOldExecutions(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "清理完成", "deleted_count": count})
}
