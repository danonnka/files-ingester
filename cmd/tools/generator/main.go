package main

import (
	"fmt"
	"os"

	"github.com/danonnka/file-ingester/internal/config"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/danonnka/file-ingester/internal/metrics"
	"github.com/danonnka/file-ingester/internal/tools/generator"
)

func main() {
	if err := logger.Init("generator"); err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v", err)
		os.Exit(1)
	}

	con := config.Load()
	if con == nil {
		logger.Infof("Error loading config")
		os.Exit(1)
	}
	conf := con.Generator
	//conf, err := config.LoadGeneratorConfig()
	/*	if err != nil {
		logger.Infof("Error loading config: %v", err)
	}*/
	metrics.Init(":9101")
	logger.Info("Prometheus metrics server started on :9100")

	logger.Info("starting generator")
	errCh := generator.Start(conf.Dir, conf.Count, conf.TimeReCreate)
	for err := range errCh {
		logger.Infof("Generator error:", err)
	}
}
