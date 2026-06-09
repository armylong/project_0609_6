package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/store"
)

func (h *APIHandler) GetStats(c *gin.Context) {
	stats, err := h.taskQuery.GetDashboardStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func (h *APIHandler) GetGroups(c *gin.Context) {
	groups, err := h.taskQuery.GetGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": groups})
}

func (h *APIHandler) GetRunningExecutions(c *gin.Context) {
	executions, err := h.taskQuery.ListRunningExecutions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": executions})
}

func (h *APIHandler) BatchPauseTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	count, err := h.taskCmd.BatchPause(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "批量暂停成功", "count": count})
}

func (h *APIHandler) BatchResumeTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	count, err := h.taskCmd.BatchResume(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "批量恢复成功", "count": count})
}

func (h *APIHandler) BatchDeleteTasks(c *gin.Context) {
	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	count, err := h.taskCmd.BatchDelete(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "批量删除成功", "count": count})
}

func (h *APIHandler) ImportTasks(c *gin.Context) {
	var tasks []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		CronExpr    string `json:"cron_expr"`
		Command     string `json:"command"`
		Args        string `json:"args"`
		Group       string `json:"group"`
		Tags        string `json:"tags"`
		Timeout     int    `json:"timeout"`
		Retries     int    `json:"retries"`
		RetryDelay  int    `json:"retry_delay"`
	}
	if err := c.ShouldBindJSON(&tasks); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	count := 0
	for _, t := range tasks {
		_, err := h.taskCmd.CreateTask(t.Name, t.Description, t.CronExpr, t.Command, t.Args, t.Group, t.Tags, t.Timeout, t.Retries, t.RetryDelay)
		if err == nil {
			count++
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "导入完成", "imported": count})
}

func (h *APIHandler) ExportTasks(c *gin.Context) {
	tasks, err := h.taskQuery.ListAllTasks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tasks})
}

func (h *APIHandler) GetTaskLogs(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	logs, total, err := h.taskQuery.ListTaskLogs(id, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs, "total": total, "page": page, "page_size": pageSize})
}

func (h *APIHandler) GetTaskReport(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	report, err := h.reportHandler.GetTaskReport(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": report})
}

func (h *APIHandler) ListExecutions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	executions, total, err := h.taskQuery.ListAllExecutions(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": executions, "total": total, "page": page, "page_size": pageSize})
}

func (h *APIHandler) GetExecution(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	exec, err := h.taskQuery.GetExecution(id)
	if err != nil || exec == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "执行记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": exec})
}

func (h *APIHandler) CancelExecution(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.CancelExecution(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "执行已取消"})
}

func (h *APIHandler) CleanExecutions(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	count, err := h.taskCmd.CleanOldExecutions(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "清理完成", "deleted_count": count})
}

func (h *APIHandler) GetNotifications(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	notifications, total, err := h.taskQuery.ListNotifications(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": notifications, "total": total, "page": page, "page_size": pageSize})
}

func (h *APIHandler) MarkNotificationRead(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.MarkNotificationRead(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已标记为已读"})
}

func (h *APIHandler) SchedulerStatus(c *gin.Context) {
	status := h.sched.GetStatus()
	c.JSON(http.StatusOK, gin.H{"data": status})
}

func (h *APIHandler) GetDailyReport(c *gin.Context) {
	report, err := h.reportHandler.GetDailyReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": report})
}

type ReportHandler struct {
	store *store.Store
}

func NewReportHandler(s *store.Store) *ReportHandler {
	return &ReportHandler{store: s}
}

func (h *ReportHandler) GetTaskReport(taskID int64) (map[string]interface{}, error) {
	var total, success, failed int
	h.store.DB.QueryRow("SELECT COUNT(*), SUM(CASE WHEN status='success' THEN 1 ELSE 0 END), SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) FROM executions WHERE task_id=?", taskID).Scan(&total, &success, &failed)
	return map[string]interface{}{
		"task_id": taskID,
		"total":   total,
		"success": success,
		"failed":  failed,
	}, nil
}

func (h *ReportHandler) GetDailyReport() (map[string]interface{}, error) {
	var total, success, failed int
	h.store.DB.QueryRow("SELECT COUNT(*), SUM(CASE WHEN status='success' THEN 1 ELSE 0 END), SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) FROM executions WHERE DATE(created_at)=DATE('now')").Scan(&total, &success, &failed)
	return map[string]interface{}{
		"date":    "today",
		"total":   total,
		"success": success,
		"failed":  failed,
	}, nil
}
