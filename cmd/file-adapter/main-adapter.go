package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	adapte "github.com/danonnka/file-ingester/internal/adapter"
	"github.com/danonnka/file-ingester/internal/config"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/danonnka/file-ingester/internal/metrics"
)

// можно запускать несколько - только если смотрят в разные папки, (иначе гонка данных)
func main() {
	if err := logger.Init("file-adapter"); err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v", err)
		os.Exit(1)
	}

	con := config.Load()
	if con == nil {
		logger.Infof("Error loading config")
		os.Exit(1)
	}
	conf := con.FileAdapter
	//conf, err := config.LoadFileAdapterConfig()

	metrics.Init(":9100")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		sig := <-sigChan
		logger.Infof("\n📥 Получен сигнал: %v. Начинаю graceful shutdown...\n", sig)
		cancel()

	}()

	fmt.Println("Prometheus metrics server started on :9100")
	fmt.Println("starting file orchestrator")
	adapte.FileAdapter(ctx, conf.Dir, conf.Endpoint)
}
