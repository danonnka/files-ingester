package adapte

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/danonnka/file-ingester/internal/adapter/filehandler/source/watcher"
	"github.com/danonnka/file-ingester/internal/adapter/filehandler/writerToServer"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/danonnka/file-ingester/internal/metrics"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf8"
)

const maxBodySize = 2 << 20

func FileAdapter(ctx context.Context, dir, endpoint string) {

	adapter, err := watcher.NewWatcher(dir) //подключает базовый watcher и запуск фоновой горутины.
	if err != nil {
		logger.Fatalf("Ошибка создания watcher: %v", err)
	}
	defer adapter.Close()
	writer := writerToServer.NewPostWriter(endpoint) //инициализация структуры для writer

	var wg sync.WaitGroup
	for {
		select {
		case <-ctx.Done():
			logger.Info("Завершение работы...")
			done := make(chan struct{})

			go func() {
				wg.Wait()
				close(done)
			}()

			select {
			case <-done:
				logger.Info("✅ Все файлы обработаны")
			case <-time.After(30 * time.Second):
				logger.Info("⚠️ Таймаут ожидания обработки файлов")
			}

			logger.Info("FileAdapter остановлен")
			return

		case filename := <-adapter.Events():
			wg.Add(1)

			go func(filename string) {
				defer wg.Done()

				defer func() {
					if r := recover(); r != nil {
						logger.Errorf("паника при обработке %s: %v", filename, r)
						if moveErr := moveToDrop(filename); moveErr != nil {
							logger.Errorf("Не удалось переместить файл после паники: %v", moveErr)
							if removeErr := os.Remove(filename); removeErr != nil { //если moveToDrop - не сработает, удаляем файл
								logger.Errorf("Не удалось удалить файл после паники: %v", removeErr)
							}
						}
						metrics.FilesFailed.Inc()
					}
				}()
				err := processFile(filename, writer)
				if err != nil { // проверка размера - типа
					logger.Errorf("skipped: %v", err)
					err = moveToDrop(filename)
					if err != nil {
						logger.Errorf("can't moveToDrop %v", err)
					}
					metrics.FilesFailed.Inc()
					return
				}

				if err := archiveAndDelete(filename); err != nil {
					logger.Errorf("archive error: %v", err)
					metrics.FilesFailed.Inc()
					return
				}
				metrics.FilesProcessed.Inc()
			}(filename)
		}
	}
}

func processFile(filename string, writer *writerToServer.PostWriter) error {
	info, err := os.Stat(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // файл уже обработан — нормально
		}
		return nil
	}
	if info.Size() > maxBodySize { //проверка на размер
		if err := moveToDrop(filename); err != nil {
			return fmt.Errorf("file too large and failed to move to drop: %w", err)
		}
		return fmt.Errorf("file too large: %s", filename)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	ext := filepath.Ext(filename)
	switch ext {
	case ".json":
		var tmp any
		if err := json.Unmarshal(data, &tmp); err != nil {
			return fmt.Errorf("invalid json")
		}
	case ".txt":
		if !utf8.Valid(data) {
			return fmt.Errorf("invalid txt")
		}
	default:
		return fmt.Errorf("unsupported file type: %s", ext)
	}

	if err := writer.Write(data); err != nil { //запись
		return err
	}
	return nil
}

func moveToDrop(filename string) error {
	if err := os.MkdirAll("drop", 0755); err != nil {
		return err
	}

	dst := filepath.Join("drop", filepath.Base(filename))
	return os.Rename(filename, dst)
}

func archiveAndDelete(filename string) error {
	if err := os.MkdirAll("archive", 0755); err != nil {
		return err
	}

	name := filepath.Base(filename)

	dst := filepath.Join("archive", name)

	return os.Rename(filename, dst)
}
