package watcher

import (
	"os"
	"path/filepath"

	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/rjeczalik/notify"
)

type Adapter struct {
	chPathes chan string
	dir      string
	eventCh  chan notify.EventInfo
}

func (a *Adapter) Close() {
	notify.Stop(a.eventCh) // Останавливаем получение событий
	close(a.eventCh)
	close(a.chPathes)
	logger.Info("Watcher: закрыт")
}

func NewWatcher(dir string) (*Adapter, error) {
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, err
	}

	// канал для событий
	eventCh := make(chan notify.EventInfo, 100)

	// IN_CLOSE_WRITE — событие "файл был закрыт после записи"
	if err := notify.Watch(dir, eventCh, notify.InCloseWrite); err != nil {
		return nil, err
	}

	a := &Adapter{
		chPathes: make(chan string),
		dir:      dir,
		eventCh:  eventCh,
	}

	// Сканируем существующие файлы
	go a.scanExistingFiles()

	// Запускаем обработчик событий
	go a.processEvents()

	return a, nil
}

func (a *Adapter) processEvents() {
	for ec := range a.eventCh {
		// Проверяем, что это событие IN_CLOSE_WRITE
		if ec.Event() == notify.InCloseWrite { // для window:notify.FileNotifyChangeLastWrite
			logger.Infof("✅ Файл готов (IN_CLOSE_WRITE): %s", ec.Path())
			a.chPathes <- ec.Path()
		}
	}
	logger.Info("Watcher: канал событий закрыт")
}

func (a *Adapter) scanExistingFiles() {
	logger.Infof("Сканирование существующих файлов в %s...", a.dir)

	entries, err := os.ReadDir(a.dir)
	if err != nil {
		logger.Errorf("Ошибка сканирования: %v", err)
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filePath := filepath.Join(a.dir, entry.Name())
		logger.Infof("Найден существующий файл: %s", filePath)
		a.chPathes <- filePath
	}

	logger.Infof("Сканирование завершено. Найдено файлов: %d", len(entries))
}
