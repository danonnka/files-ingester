package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/danonnka/file-ingester/internal/config"
	"github.com/danonnka/file-ingester/internal/db_parsers/db"
	"github.com/danonnka/file-ingester/internal/db_parsers/model"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/twmb/franz-go/pkg/kgo"
	"os"
	"os/signal"
	"syscall"
)

// Структуры совпадают с тем, что отправляет producer
type MaterialsMessage struct {
	Materials map[string]*MaterialMessage `json:"Materials"`
}

type MaterialMessage struct {
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

// можно запускать несколько (kafka распределит партиции-(часть топика))
func main() {
	if err := logger.Init("parser-all-materials"); err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v", err)
		os.Exit(1)
	}
	logger.Info("Запуск consumer-all")

	cfg, err := config.LoadPostgresConfig()
	if err != nil {
		logger.Fatalf("Ошибка подключения к БД: %v", err)
	}

	//Подключение к PostgreSQL
	dbConn, err := db.InitPostgres(
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
	)

	if err != nil {
		logger.Fatalf("Ошибка подключения к БД: %v", err)
	}
	storage := db.NewGormStorage(dbConn)

	// Настройка клиента Consumer
	opts := []kgo.Opt{
		kgo.SeedBrokers("localhost:9092"),
		kgo.ConsumerGroup("all-materials-parser-group"),   // Имя группы потребителей
		kgo.ConsumeTopics("test-topic"),                   // Топики для чтения
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), // Начинать с начала
	}

	// Создание клиента
	cl, err := kgo.NewClient(opts...)
	if err != nil {
		logger.Fatalf("Ошибка создания consumer: %v", err)
	}
	defer cl.Close()

	// Обработка сигналов для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		logger.Info("\nПолучен сигнал завершения...")
		cancel()
	}()

	logger.Info("Consumer запущен. Читаю сообщения из топика 'test-topic'...")

	// 4. Основной цикл чтения сообщений
	for {
		select {
		case <-ctx.Done():
			logger.Info("Завершение работы consumer...")
			return
		default:
			func() {
				defer func() {
					if r := recover(); r != nil {
						logger.Errorf(" ПАНИКА в consumer: %v", r)
					}
				}()
				fetches := cl.PollFetches(ctx)
				if fetches.IsClientClosed() {
					return
				}

				if errs := fetches.Errors(); len(errs) > 0 {
					logger.Errorf("Ошибки при чтении: %v", errs)
					return
				}

				iter := fetches.RecordIter()
				for !iter.Done() {
					record := iter.Next()
					if err := processMessage(record, storage); err != nil {
						logger.Errorf("Ошибка обработки сообщения: %v", err)
					}
				}

			}()
		}
	}
}

// Функция обработки сообщений
func processMessage(record *kgo.Record, storage db.Storage) error {
	var gen MaterialsMessage
	if err := json.Unmarshal(record.Value, &gen); err != nil {
		return fmt.Errorf("json parse error: %w", err)
	}

	for name, material := range gen.Materials {
		logger.Infof("Обрабатываем материал %s: %d", name, material.Amount)
		if err := DataToDB(storage, name, material.Amount); err != nil {
			return fmt.Errorf("db save error for %s: %w", name, err)
		}
	}
	return nil
}

func DataToDB(storage db.Storage, name string, amount int64) error {
	m := &model.AllMaterial{ // ← используем AllMaterial
		Name:   name,
		Amount: amount,
	}
	return storage.SaveAll(m)
}
