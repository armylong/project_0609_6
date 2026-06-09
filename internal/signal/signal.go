package signal

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

type ShutdownHook func() error

type GracefulShutdown struct {
	hooks []ShutdownHook
}

func NewGracefulShutdown() *GracefulShutdown {
	return &GracefulShutdown{}
}

func (gs *GracefulShutdown) AddHook(hook ShutdownHook) {
	gs.hooks = append(gs.hooks, hook)
}

func (gs *GracefulShutdown) Wait() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	sig := <-quit
	log.Printf("收到信号 %v, 开始优雅关闭...", sig)

	for i := len(gs.hooks) - 1; i >= 0; i-- {
		if err := gs.hooks[i](); err != nil {
			log.Printf("关闭钩子执行失败: %v", err)
		}
	}

	log.Println("优雅关闭完成")
}
