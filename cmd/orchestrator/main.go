package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/danonnka/file-ingester/internal/config"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/danonnka/file-ingester/internal/orchestrator"
)

// можно запустить несколько экземпляров на разынх портах
func main() {
	if err := logger.Init("orchestrator"); err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v\n", err) // ← используем fmt
		os.Exit(1)
	}
	con := config.Load()
	if con == nil {
		logger.Infof("Error loading config")
		os.Exit(1)
	}
	conf := con.Orchestrator
	//conf, err := config.LoadOrchestratorConfig()

	logger.Info("Запуск orchestrator")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		sig := <-sigChan
		logger.Infof("📥 Получен сигнал: %v. Начинаю graceful shutdown...", sig)
		cancel()
	}()
	// Запускаем оркестратор в горутине

	err := orchestrator.Listen(conf.ServerAddr, conf.KafkaAddr, ctx)
	if err != nil {
		logger.Errorf("Ошибка работы orchestrator: %v", err)
		os.Exit(1)
	}
	logger.Info("✅ Orchestrator остановлен")
}
