package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/DaniroKing/site-monitor/internal/config"
	"github.com/DaniroKing/site-monitor/internal/models"
	"github.com/DaniroKing/site-monitor/internal/monitor"
	"github.com/DaniroKing/site-monitor/internal/storage"
)

func main() {
	// Загрузка конфигурации
	cfg := config.Load()

	// Инициализация компонентов
	storage := storage.NewMemoryStorage(1000)
	checker := monitor.NewChecker(cfg.Monitor.Timeout, cfg.Monitor.SlowThreshold)
	monitorService := monitor.NewMonitor(checker, storage)

	// Добавляем тестовые сайты
	monitorService.AddWebsite(&models.Website{
		URL:      "https://google.com",
		Name:     "Google",
		Interval: 60,
		Enabled:  true,
	})
	monitorService.AddWebsite(&models.Website{
		URL:      "https://github.com",
		Name:     "GitHub",
		Interval: 120,
		Enabled:  true,
	})

	// Запуск мониторинга в фоне
	go monitorService.Start()
	defer monitorService.Stop()

	// Настройка HTTP сервера
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/websites", func(w http.ResponseWriter, r *http.Request) {
		websitesHandler(monitorService, w, r)
	})
	http.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		statsHandler(monitorService, w, r)
	})

	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := http.ListenAndServe(":"+cfg.Server.Port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Site Monitor</title>
	</head>
	<body>
		<h1>Site Monitor Service</h1>
		<p>API Endpoints:</p>
		<ul>
			<li>GET /api/websites - List monitored websites</li>
			<li>GET /api/stats - Get monitoring statistics</li>
		</ul>
	</body>
	</html>
	`)
}

func websitesHandler(monitorService *monitor.Monitor, w http.ResponseWriter, r *http.Request) {
	websites := monitorService.GetWebsites()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(websites)
}

func statsHandler(monitorService *monitor.Monitor, w http.ResponseWriter, r *http.Request) {
	stats := monitorService.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}