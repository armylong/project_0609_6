package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/query"
	"cron-scheduler_zzl/internal/scheduler"
	"cron-scheduler_zzl/internal/store"
)

type APIHandler struct {
	taskCmd       *command.TaskCommand
	taskQuery     *query.TaskQuery
	sched         *scheduler.Scheduler
	reportHandler *ReportHandler
}

func NewAPIHandler(taskCmd *command.TaskCommand, taskQuery *query.TaskQuery, sched *scheduler.Scheduler, store *store.Store) *APIHandler {
	return &APIHandler{
		taskCmd:       taskCmd,
		taskQuery:     taskQuery,
		sched:         sched,
		reportHandler: NewReportHandler(store),
	}
}

func (h *APIHandler) CreateTask(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		CronExpr    string `json:"cron_expr" binding:"required"`
		Command     string `json:"command" binding:"required"`
		Args        string `json:"args"`
		Timeout     int    `json:"timeout"`
		Retries     int    `json:"retries"`
		RetryDelay  int    `json:"retry_delay"`
		Group       string `json:"group"`
		Tags        string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskCmd.CreateTask(req.Name, req.Description, req.CronExpr, req.Command, req.Args, req.Group, req.Tags, req.Timeout, req.Retries, req.RetryDelay)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.sched.AddTask(task)
	c.JSON(http.StatusCreated, gin.H{"data": task})
}

func (h *APIHandler) GetTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	task, err := h.taskQuery.GetTask(id)
	if err != nil || task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *APIHandler) ListTasks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	group := c.Query("group")
	if group != "" {
		tasks, err := h.taskQuery.ListTasksByGroup(group)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": tasks, "total": len(tasks)})
		return
	}

	status := c.Query("status")
	if status != "" {
		tasks, err := h.taskQuery.ListTasksByStatus(model.TaskStatus(status))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": tasks, "total": len(tasks)})
		return
	}

	tasks, total, err := h.taskQuery.ListTasks(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tasks, "total": total, "page": page, "page_size": pageSize,
	})
}

func (h *APIHandler) UpdateTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		CronExpr    string `json:"cron_expr"`
		Command     string `json:"command"`
		Args        string `json:"args"`
		Timeout     int    `json:"timeout"`
		Retries     int    `json:"retries"`
		RetryDelay  int    `json:"retry_delay"`
		Group       string `json:"group"`
		Tags        string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskCmd.UpdateTask(id, req.Name, req.Description, req.CronExpr, req.Command, req.Args, req.Group, req.Tags, req.Timeout, req.Retries, req.RetryDelay)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.sched.UpdateTask(task)
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *APIHandler) DeleteTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.DeleteTask(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.sched.RemoveTask(id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *APIHandler) PauseTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.PauseTask(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.sched.RemoveTask(id)
	c.JSON(http.StatusOK, gin.H{"message": "任务已暂停"})
}

func (h *APIHandler) ResumeTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.taskCmd.ResumeTask(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	task, _ := h.taskQuery.GetTask(id)
	if task != nil {
		h.sched.AddTask(task)
	}
	c.JSON(http.StatusOK, gin.H{"message": "任务已恢复"})
}

func (h *APIHandler) TriggerTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	exec, err := h.taskCmd.TriggerTask(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": exec})
}
