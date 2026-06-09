package router

import (
	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/metric"
	"cron-scheduler_zzl/internal/query"
	"cron-scheduler_zzl/internal/scheduler"
	"cron-scheduler_zzl/internal/store"
)

type Router struct {
	engine          *gin.Engine
	apiHandler      *APIHandler
	execHandler     *ExecutionHandler
	batchHandler    *BatchHandler
	dashboardHandler *DashboardHandler
	webhookHandler  *WebhookHandler
	groupTagHandler *GroupTagHandler
	metricsHandler  *MetricsHandler
	reportHandler   *ReportHandler
	scheduleHandler *ScheduleHandler
}

func NewRouter(
	engine *gin.Engine,
	taskCmd *command.TaskCommand,
	taskQuery *query.TaskQuery,
	sched *scheduler.Scheduler,
	store *store.Store,
	collector *metric.MetricsCollector,
) *Router {
	return &Router{
		engine:           engine,
		apiHandler:       NewAPIHandler(taskCmd, taskQuery, sched, store),
		execHandler:      NewExecutionHandler(taskCmd, taskQuery),
		batchHandler:     NewBatchHandler(taskCmd, taskQuery, sched),
		dashboardHandler: NewDashboardHandler(taskCmd, taskQuery, store),
		webhookHandler:   NewWebhookHandler(store),
		groupTagHandler:  NewGroupTagHandler(store),
		metricsHandler:   NewMetricsHandler(collector),
		reportHandler:    NewReportHandler(store),
		scheduleHandler:  NewScheduleHandler(store),
	}
}

func (r *Router) Setup() {
	api := r.engine.Group("/api/v1")
	{
		tasks := api.Group("/tasks")
		{
			tasks.POST("", r.apiHandler.CreateTask)
			tasks.GET("", r.apiHandler.ListTasks)
			tasks.GET("/:id", r.apiHandler.GetTask)
			tasks.PUT("/:id", r.apiHandler.UpdateTask)
			tasks.DELETE("/:id", r.apiHandler.DeleteTask)
			tasks.POST("/:id/pause", r.apiHandler.PauseTask)
			tasks.POST("/:id/resume", r.apiHandler.ResumeTask)
			tasks.POST("/:id/trigger", r.apiHandler.TriggerTask)
			tasks.GET("/:id/logs", r.dashboardHandler.GetTaskLogs)
			tasks.POST("/:id/tags", r.groupTagHandler.AddTagToTask)
			tasks.DELETE("/:id/tags/:tag", r.groupTagHandler.RemoveTagFromTask)
		}

		executions := api.Group("/executions")
		{
			executions.GET("", r.execHandler.ListExecutions)
			executions.GET("/running", r.execHandler.GetRunningExecutions)
			executions.GET("/:id", r.execHandler.GetExecution)
			executions.POST("/:id/cancel", r.execHandler.CancelExecution)
			executions.DELETE("", r.execHandler.CleanExecutions)
		}

		batch := api.Group("/batch")
		{
			batch.POST("/pause", r.batchHandler.BatchPauseTasks)
			batch.POST("/resume", r.batchHandler.BatchResumeTasks)
			batch.POST("/delete", r.batchHandler.BatchDeleteTasks)
			batch.POST("/trigger", r.batchHandler.BatchTriggerTasks)
			batch.POST("/move-group", r.batchHandler.BatchMoveGroup)
			batch.POST("/add-tags", r.batchHandler.BatchAddTags)
		}

		dashboard := api.Group("/dashboard")
		{
			dashboard.GET("/stats", r.dashboardHandler.GetStats)
			dashboard.GET("/notifications", r.dashboardHandler.GetNotifications)
			dashboard.PUT("/notifications/:id/read", r.dashboardHandler.MarkNotificationRead)
			dashboard.GET("/scheduler-status", r.dashboardHandler.GetSchedulerStatus)
			dashboard.GET("/system-info", r.dashboardHandler.GetSystemInfo)
			dashboard.GET("/health", r.dashboardHandler.GetHealthCheck)
		}

		webhooks := api.Group("/webhooks")
		{
			webhooks.POST("", r.webhookHandler.CreateWebhook)
			webhooks.GET("", r.webhookHandler.ListWebhooks)
			webhooks.GET("/:id", r.webhookHandler.GetWebhook)
			webhooks.PUT("/:id", r.webhookHandler.UpdateWebhook)
			webhooks.DELETE("/:id", r.webhookHandler.DeleteWebhook)
			webhooks.POST("/:id/test", r.webhookHandler.TestWebhook)
		}

		groups := api.Group("/groups")
		{
			groups.POST("", r.groupTagHandler.CreateGroup)
			groups.GET("", r.groupTagHandler.ListGroups)
			groups.DELETE("/:name", r.groupTagHandler.DeleteGroup)
			groups.POST("/move", r.groupTagHandler.MoveTasksToGroup)
		}

		tags := api.Group("/tags")
		{
			tags.POST("", r.groupTagHandler.CreateTag)
			tags.GET("", r.groupTagHandler.ListTags)
			tags.DELETE("/:name", r.groupTagHandler.DeleteTag)
			tags.GET("/stats", r.groupTagHandler.GetTagStats)
		}

		reports := api.Group("/reports")
		{
			reports.GET("/daily", r.reportHandler.GetDailyReport)
			reports.GET("/task/:id", r.reportHandler.GetTaskReport)
			reports.GET("/tasks", r.reportHandler.GetAllTaskReports)
		}

		schedules := api.Group("/schedules")
		{
			schedules.POST("", r.scheduleHandler.ScheduleTask)
			schedules.GET("/pending", r.scheduleHandler.GetPendingSchedules)
			schedules.GET("/task/:task_id", r.scheduleHandler.GetTaskSchedules)
			schedules.DELETE("", r.scheduleHandler.CleanOldSchedules)
			schedules.POST("/recurring", r.scheduleHandler.ScheduleRecurring)
		}

		metrics := api.Group("/metrics")
		{
			metrics.GET("", r.metricsHandler.GetMetrics)
			metrics.GET("/counters", r.metricsHandler.GetCounters)
			metrics.GET("/histograms", r.metricsHandler.GetHistograms)
		}
	}
}
