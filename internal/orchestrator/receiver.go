package orchestrator

import (
	"context"
	"fmt"
	"github.com/danonnka/file-ingester/internal/kafka/producer"
	"github.com/danonnka/file-ingester/internal/logger"
	"io"
	"net/http"
	"time"
)

func Listen(addr string, KafkaAddr string, ctx context.Context) error {

	server := &http.Server{
		Addr:    addr,
		Handler: nil,
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		body, err := io.ReadAll(r.Body)
		if err != nil {
			logger.Errorf("read body error: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		data := producer.NewData("test-topic", body)

		// отправляет сообщение в kafak
		if err := producer.Producer(data, KafkaAddr); err != nil {
			logger.Errorf("producer error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	errCh := make(chan error, 1)
	go func() {
		logger.Infof("HTTP server started on %v", addr)
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("остановка http сервиса")
		shutdown, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()
		err := server.Shutdown(shutdown)
		if err != nil {
			return fmt.Errorf("ошибка при остановке сервера: %w", err)
		}
		logger.Info("✅ HTTP сервер остановлен")
		return nil
	case err := <-errCh:
		return err
	}
}
