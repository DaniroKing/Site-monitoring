package monitor

import (
	"sync"
	"time"
	
	"github.com/DaniroKing/site-monitor/internal/models"
	"github.com/DaniroKing/site-monitor/pkg/logger"
)

type Monitor struct {
	checker  *Checker
	storage  Storage
	websites map[string]*models.Website
	mu       sync.RWMutex
	done     chan struct{}
	logger   *logger.Logger
}

type Storage interface {
	SaveResult(result models.CheckResult)
	GetStats(url string) models.Stats
	GetAllStats() map[string]models.Stats
}

func NewMonitor(checker *Checker, storage Storage) *Monitor {
	return &Monitor{
		checker:  checker,
		storage:  storage,
		websites: make(map[string]*models.Website),
		done:     make(chan struct{}),
		logger:   logger.New(),
	}
}

func (m *Monitor) AddWebsite(website *models.Website) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.websites[website.URL] = website
	m.logger.Info("Website added to monitor: " + website.URL)
}

func (m *Monitor) RemoveWebsite(url string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	delete(m.websites, url)
	m.logger.Info("Website removed from monitor: " + url)
}

func (m *Monitor) GetWebsites() []*models.Website {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	websites := make([]*models.Website, 0, len(m.websites))
	for _, website := range m.websites {
		websites = append(websites, website)
	}
	
	return websites
}

func (m *Monitor) GetStats() map[string]models.Stats {
	return m.storage.GetAllStats()
}

func (m *Monitor) Start() {
	m.logger.Info("Starting website monitor")
	
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			m.checkAllWebsites()
		case <-m.done:
			m.logger.Info("Monitor stopped")
			return
		}
	}
}

func (m *Monitor) Stop() {
	close(m.done)
}

func (m *Monitor) checkAllWebsites() {
	m.mu.RLock()
	websites := make([]*models.Website, 0, len(m.websites))
	for _, website := range m.websites {
		if website.Enabled {
			websites = append(websites, website)
		}
	}
	m.mu.RUnlock()
	
	var wg sync.WaitGroup
	for _, website := range websites {
		wg.Add(1)
		go func(w *models.Website) {
			defer wg.Done()
			m.checkWebsite(w)
		}(website)
	}
	wg.Wait()
}

func (m *Monitor) checkWebsite(website *models.Website) {
	result := m.checker.CheckWebsite(website.URL)
	m.storage.SaveResult(result)
	
	m.logger.Debug("Website check completed: " + website.URL + " - " + result.Status)
}

func (m *Monitor) CheckNow(url string) models.CheckResult {
	m.mu.RLock()
	website, exists := m.websites[url]
	m.mu.RUnlock()
	
	if !exists {
		return models.CheckResult{
			URL:       url,
			Timestamp: time.Now(),
			Status:    "down",
			Error:     "Website not found in monitor list",
		}
	}
	
	result := m.checker.CheckWebsite(website.URL)
	m.storage.SaveResult(result)
	
	return result
}