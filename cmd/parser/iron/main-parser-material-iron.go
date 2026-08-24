package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/danonnka/file-ingester/internal/config"
	"github.com/danonnka/file-ingester/internal/db_parsers/db"
	"github.com/danonnka/file-ingester/internal/db_parsers/model"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/twmb/franz-go/pkg/kgo"
)

// Структуры для парсинга JSON из Kafka
type MaterialsMessage struct {
	Materials map[string]*MaterialMessage `json:"Materials"`
}

type MaterialMessage struct {
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

func main() {
	if err := logger.Init("parser-iron"); err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v", err)
		os.Exit(1)
	}
	logger.Info("Запуск consumer-iron")

	// Загрузка конфига PostgreSQL
	cfg, err := config.LoadPostgresConfig()
	if err != nil {
		logger.Infof("Ошибка загрузки конфига, использую дефолты: %v", err)
	}

	// Подключение к PostgreSQL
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
		kgo.ConsumerGroup("iron-parser-group"),
		kgo.ConsumeTopics("test-topic"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	}

	cl, err := kgo.NewClient(opts...)
	if err != nil {
		logger.Fatalf("Ошибка создания consumer: %v", err)
	}
	defer cl.Close()

	// Graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Info("Получен сигнал завершения...")
		cancel()
	}()

	logger.Info("Consumer запущен. Читаю сообщения из топика 'test-topic'...")

	// Основной цикл чтения сообщений
	for {
		select {
		case <-ctx.Done():
			logger.Info("Завершение работы consumer...")
			return
		default:
			func() {
				defer func() {
					if r := recover(); r != nil {
						logger.Errorf("ПАНИКА в consumer: %v", r)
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

// processMessage обрабатывает сообщение и сохраняет только iron
func processMessage(record *kgo.Record, storage db.Storage) error {
	var gen MaterialsMessage
	if err := json.Unmarshal(record.Value, &gen); err != nil {
		return fmt.Errorf("json parse error: %w", err)
	}

	iron, ok := gen.Materials["iron"]
	if !ok {
		logger.Infof("Материал 'iron' не найден в сообщении, пропускаем")
		return nil
	}

	logger.Infof("Обрабатываем iron: %s = %d", iron.Name, iron.Amount)

	// Сохраняем в таблицу iron_materials
	m := &model.IronMaterial{
		Name:   iron.Name,
		Amount: iron.Amount,
	}
	return storage.SaveIron(m)
}
