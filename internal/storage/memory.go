package storage

import (
	"sync"
	"time"
	
	"github.com/DaniroKing/site-monitor/internal/models"
)

type MemoryStorage struct {
	mu       sync.RWMutex
	results  map[string][]models.CheckResult
	maxPerURL int
}

func NewMemoryStorage(maxPerURL int) *MemoryStorage {
	return &MemoryStorage{
		results:  make(map[string][]models.CheckResult),
		maxPerURL: maxPerURL,
	}
}

func (s *MemoryStorage) SaveResult(result models.CheckResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	results := s.results[result.URL]
	results = append(results, result)
	
	if len(results) > s.maxPerURL {
		results = results[len(results)-s.maxPerURL:]
	}
	
	s.results[result.URL] = results
}

func (s *MemoryStorage) GetStats(url string) models.Stats {
	s.mu.RLock()
	results, exists := s.results[url]
	s.mu.RUnlock()
	
	if !exists || len(results) == 0 {
		return models.Stats{URL: url}
	}
	
	var successful, failed int
	var totalResponseTime time.Duration
	
	for _, result := range results {
		if result.Status == "up" {
			successful++
		} else {
			failed++
		}
		totalResponseTime += result.ResponseTime
	}
	
	totalChecks := successful + failed
	uptimePercent := float64(successful) / float64(totalChecks) * 100
	avgResponse := float64(totalResponseTime) / float64(totalChecks)
	
	return models.Stats{
		URL:           url,
		UptimePercent: uptimePercent,
		TotalChecks:   totalChecks,
		Successful:    successful,
		Failed:        failed,
		AvgResponse:   avgResponse,
	}
}

func (s *MemoryStorage) GetAllStats() map[string]models.Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	stats := make(map[string]models.Stats)
	for url := range s.results {
		stats[url] = s.GetStats(url)
	}
	
	return stats
}