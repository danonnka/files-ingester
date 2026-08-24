package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

var (
	infoLog  *log.Logger
	errorLog *log.Logger
)

// Init инициализирует логгер для конкретного сервиса
func Init(serviceName string) error {
	// Создаём папку logs, если её нет
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("не могу создать папку logs: %w", err)
	}

	// Создаём файлы для логов
	infoFile, err := os.OpenFile(
		filepath.Join("logs", fmt.Sprintf("%s.log", serviceName)),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return fmt.Errorf("не могу создать info лог: %w", err)
	}

	errorFile, err := os.OpenFile(
		filepath.Join("logs", fmt.Sprintf("%s-error.log", serviceName)),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return fmt.Errorf("не могу создать error лог: %w", err)
	}

	// Info пишется в файл
	infoLog = log.New(infoFile, "[INFO] ", log.LstdFlags)

	// Error пишется в error-файл и в консоль
	errorLog = log.New(io.MultiWriter(errorFile, os.Stderr), "[ERROR] ", log.LstdFlags|log.Lshortfile)

	return nil
}

// Info логирует информационное сообщение
func Info(msg string) {
	if infoLog != nil {
		infoLog.Println(msg)
	}
}

// Infof логирует информационное сообщение с форматированием
func Infof(format string, v ...interface{}) {
	if infoLog != nil {
		infoLog.Printf(format, v...)
	}
}

// Error логирует ошибку
func Error(err error) {
	if errorLog != nil {
		errorLog.Println(err)
	}
}

// Errorf логирует ошибку с форматированием
func Errorf(format string, v ...interface{}) {
	if errorLog != nil {
		errorLog.Printf(format, v...)
	}
}
func Fatalf(format string, v ...interface{}) {
	if errorLog != nil {
		errorLog.Printf(format, v...)
	}
	// Также выводим в stderr для гарантии
	log.Printf(format, v...)
	os.Exit(1)
}
