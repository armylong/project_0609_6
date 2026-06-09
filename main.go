package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/cmd"
	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/config"
	"cron-scheduler_zzl/internal/executor"
	"cron-scheduler_zzl/internal/logger"
	"cron-scheduler_zzl/internal/notification"
	"cron-scheduler_zzl/internal/query"
	"cron-scheduler_zzl/internal/scheduler"
	"cron-scheduler_zzl/internal/store"
)

func main() {
	cfg := config.Load()

	logger.Init(cfg.LogLevel, "data/logs")
	defer logger.Close()

	logger.Info("Cron Scheduler 启动中...")

	s, err := store.NewStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer s.Close()

	taskCmd := command.NewTaskCommand(s)
	taskQuery := query.NewTaskQuery(s)
	exec := executor.NewExecutor(s)
	sched := scheduler.NewScheduler(s, exec)

	notifMgr := notification.NewNotificationManager(s)
	notifMgr.AddChannel(notification.NewLogChannel())
	logger.Info("通知管理器已初始化")

	if len(os.Args) > 1 && os.Args[1] != "serve" {
		cli := cmd.NewCLI(taskCmd, taskQuery)
		cli.Run(os.Args[1:])
		return
	}

	if err := sched.Start(); err != nil {
		log.Fatalf("调度器启动失败: %v", err)
	}
	defer sched.Stop()

	gin.SetMode(cfg.Mode)
	engine := gin.Default()

	apiHandler := cmd.NewAPIHandler(taskCmd, taskQuery, sched, s)

	engine.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	engine.Use(func(c *gin.Context) {
		logger.Info("[%s] %s %s", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		c.Next()
	})

	api := engine.Group("/api/v1")
	{
		tasks := api.Group("/tasks")
		{
			tasks.POST("", apiHandler.CreateTask)
			tasks.GET("", apiHandler.ListTasks)
			tasks.GET("/stats", apiHandler.GetStats)
			tasks.GET("/groups", apiHandler.GetGroups)
			tasks.GET("/running", apiHandler.GetRunningExecutions)
			tasks.POST("/batch/pause", apiHandler.BatchPauseTasks)
			tasks.POST("/batch/resume", apiHandler.BatchResumeTasks)
			tasks.POST("/batch/delete", apiHandler.BatchDeleteTasks)
			tasks.POST("/import", apiHandler.ImportTasks)
			tasks.GET("/export", apiHandler.ExportTasks)
			tasks.GET("/:id", apiHandler.GetTask)
			tasks.PUT("/:id", apiHandler.UpdateTask)
			tasks.DELETE("/:id", apiHandler.DeleteTask)
			tasks.PUT("/:id/pause", apiHandler.PauseTask)
			tasks.PUT("/:id/resume", apiHandler.ResumeTask)
			tasks.POST("/:id/trigger", apiHandler.TriggerTask)
			tasks.GET("/:id/logs", apiHandler.GetTaskLogs)
			tasks.GET("/:id/report", apiHandler.GetTaskReport)
		}

		executions := api.Group("/executions")
		{
			executions.GET("", apiHandler.ListExecutions)
			executions.GET("/running", apiHandler.GetRunningExecutions)
			executions.GET("/:id", apiHandler.GetExecution)
			executions.PUT("/:id/cancel", apiHandler.CancelExecution)
			executions.DELETE("/clean", apiHandler.CleanExecutions)
		}

		api.GET("/notifications", apiHandler.GetNotifications)
		api.PUT("/notifications/:id/read", apiHandler.MarkNotificationRead)
		api.GET("/scheduler/status", apiHandler.SchedulerStatus)
		api.GET("/reports/daily", apiHandler.GetDailyReport)
	}

	addr := fmt.Sprintf(":%s", cfg.Port)
	logger.Info("Cron Scheduler 服务启动在 %s", addr)
	logger.Info("CLI用法: ./cron-scheduler task list")
	log.Printf("Cron Scheduler 服务启动在 %s", addr)
	log.Printf("CLI用法: ./cron-scheduler task list")
	if err := engine.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
