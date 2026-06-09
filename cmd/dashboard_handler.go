package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/query"
	"cron-scheduler_zzl/internal/store"
)

type DashboardHandler struct {
	taskCmd   *command.TaskCommand
	taskQuery *query.TaskQuery
	store     *store.Store
}

func NewDashboardHandler(taskCmd *command.TaskCommand, taskQuery *query.TaskQuery, store *store.Store) *DashboardHandler {
	return &DashboardHandler{
		taskCmd:   taskCmd,
		taskQuery: taskQuery,
		store:     store,
	}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	stats, err := h.taskQuery.GetDashboardStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func (h *DashboardHandler) GetGroups(c *gin.Context) {
	groups, err := h.taskQuery.GetGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": groups})
}

func (h *DashboardHandler) GetNotifications(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	notifications, total, err := h.taskQuery.ListNotifications(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": notifications, "total": total, "page": page, "page_size": pageSize,
	})
}

func (h *DashboardHandler) GetTaskLogs(c *gin.Context) {
	taskID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	logs, total, err := h.taskQuery.ListTaskLogs(taskID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": logs, "total": total, "page": page, "page_size": pageSize,
	})
}

func (h *DashboardHandler) MarkNotificationRead(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.MarkNotificationRead(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已标记已读"})
}

func (h *DashboardHandler) GetSchedulerStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "running",
	})
}

func (h *DashboardHandler) GetSystemInfo(c *gin.Context) {
	info := map[string]interface{}{
		"version":     "1.0.0",
		"go_version":  "1.21",
		"database":    "sqlite",
		"architecture": "cqrs",
	}
	c.JSON(http.StatusOK, gin.H{"data": info})
}

func (h *DashboardHandler) GetHealthCheck(c *gin.Context) {
	if err := h.store.DB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
