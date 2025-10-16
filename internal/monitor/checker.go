package monitor

import (
	"context"
	"fmt"
	"net/http"
	"time"
	
	"github.com/DaniroKing/site-monitor/internal/models"
)

type Checker struct {
	timeout       time.Duration
	slowThreshold time.Duration
	client        *http.Client
}

func NewChecker(timeout, slowThreshold int) *Checker {
	return &Checker{
		timeout:       time.Duration(timeout) * time.Second,
		slowThreshold: time.Duration(slowThreshold) * time.Millisecond,
		client: &http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		},
	}
}

func (c *Checker) CheckWebsite(url string) models.CheckResult {
	start := time.Now()
	
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return models.CheckResult{
			URL:       url,
			Timestamp: time.Now(),
			Status:    "down",
			Error:     fmt.Sprintf("Request error: %v", err),
		}
	}
	
	req.Header.Set("User-Agent", "SiteMonitor/1.0")
	
	resp, err := c.client.Do(req)
	responseTime := time.Since(start)
	
	if err != nil {
		return models.CheckResult{
			URL:         url,
			Timestamp:   time.Now(),
			Status:      "down",
			ResponseTime: responseTime,
			Error:       fmt.Sprintf("Request failed: %v", err),
		}
	}
	defer resp.Body.Close()
	
	status := "up"
	if resp.StatusCode >= 400 {
		status = "down"
	} else if responseTime > c.slowThreshold {
		status = "slow"
	}
	
	return models.CheckResult{
		URL:         url,
		Timestamp:   time.Now(),
		Status:      status,
		StatusCode:  resp.StatusCode,
		ResponseTime: responseTime,
	}
}