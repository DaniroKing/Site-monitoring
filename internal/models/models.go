package models

import "time"

type Website struct {
	URL      string    `json:"url"`
	Name     string    `json:"name"`
	Interval int       `json:"interval"`
	Enabled  bool      `json:"enabled"`
}

type CheckResult struct {
	URL         string        `json:"url"`
	Timestamp   time.Time     `json:"timestamp"`
	Status      string        `json:"status"`
	StatusCode  int           `json:"statusCode"`
	ResponseTime time.Duration `json:"responseTime"`
	Error       string        `json:"error,omitempty"`
}

type Stats struct {
	URL           string  `json:"url"`
	UptimePercent float64 `json:"uptimePercent"`
	TotalChecks   int     `json:"totalChecks"`
	Successful    int     `json:"successful"`
	Failed        int     `json:"failed"`
	AvgResponse   float64 `json:"avgResponseTime"`
}