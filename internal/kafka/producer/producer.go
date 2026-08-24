package producer

import (
	"context"
	"fmt"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/twmb/franz-go/pkg/kgo"
	"time"
)

type DataToProducer struct {
	Topic string
	Value []byte
}

func NewData(topic string, value []byte) DataToProducer {
	return DataToProducer{
		Topic: topic,
		Value: value,
	}
}

// отправляет сообщение в kafak
func Producer(data DataToProducer, AddrKafka string) error {
	opts := []kgo.Opt{
		kgo.SeedBrokers(AddrKafka),
	}

	cl, err := kgo.NewClient(opts...)
	if err != nil {
		return fmt.Errorf("client create error: %w", err)
	}
	defer cl.Close()

	// Таймаут для операции
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	record := &kgo.Record{
		Topic: data.Topic,
		Value: data.Value,
	}
	logger.Infof("Отправка в Kafka: topic=%s, size=%d bytes", data.Topic, len(data.Value))

	err = cl.ProduceSync(ctx, record).FirstErr()
	if err != nil {
		logger.Errorf("❌ Ошибка отправки в Kafka: %v", err)
		return fmt.Errorf("produce error: %w", err)
	}
	logger.Info("Сообщение успешно отправлено!")
	return nil
}
