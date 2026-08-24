package generator

import (
	"encoding/json"
	"fmt"
	"github.com/danonnka/file-ingester/internal/logger"
	"github.com/danonnka/file-ingester/internal/metrics"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

type Generator struct {
	Materials map[string]*Material
}

type Material struct {
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

func NewGenerator() *Generator {
	return &Generator{
		Materials: map[string]*Material{
			"iron":    {Name: "iron", Amount: 2},
			"plastic": {Name: "plastic", Amount: 5},
			"water":   {Name: "water", Amount: 1},
		},
	}
}

// Обновляем значения
func (g *Generator) Generate(numbersOfFile int) {
	for i := 0; i < numbersOfFile; i++ {
		for _, material := range g.Materials {
			material.Amount += int64(rand.Intn(10))
		}
	}
}

// Записываем в файл
func (g *Generator) SaveToFile(dir string) error {

	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}

	now := time.Now()
	fileName := fmt.Sprintf("file_%s.json",
		now.Format("2006-01-02_15-04-05.000"),
	)

	fullPath := filepath.Join(dir, fileName)

	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fullPath, data, 0644)
}

func Start(dir string, numbersOfFile int, timeReCreate time.Duration) <-chan error {
	errCh := make(chan error)
	generator := NewGenerator()

	ticker := time.NewTicker(timeReCreate)
	defer ticker.Stop()

	for {
		<-ticker.C

		generator.Generate(numbersOfFile)

		err := generator.SaveToFile(dir)
		if err != nil {
			metrics.FilesFailed.Inc()
			errCh <- err
			continue
		}
		metrics.FilesProcessed.Inc()
		logger.Info("Файл создан")
	}
}
