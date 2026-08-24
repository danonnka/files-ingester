package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"log"
	"net/http"
)

var (
	FilesProcessed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "files_processed_total",
		Help: "Total number of files successfully processed",
	})
	FilesFailed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "files_failed_total",
		Help: "Total number of files failed processing",
	})
)

func Init(addr string) {
	prometheus.MustRegister(FilesProcessed, FilesFailed)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("Prometheus server failed: %v", err)
		}
	}()
}
