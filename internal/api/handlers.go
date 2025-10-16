package api

// Удаляем Gin зависимости, оставляем только интерфейс
type MonitorService interface {
	AddWebsite(website *Website)
	RemoveWebsite(url string)
	GetWebsites() []*Website
	CheckNow(url string) CheckResult
	GetStats() map[string]Stats
}

// Добавляем типы, которые были в models
type Website struct {
	URL      string `json:"url"`
	Name     string `json:"name"`
	Interval int    `json:"interval"`
	Enabled  bool   `json:"enabled"`
}

type CheckResult struct {
	URL         string `json:"url"`
	Status      string `json:"status"`
	StatusCode  int    `json:"statusCode"`
	ResponseTime int64 `json:"responseTime"`
	Error       string `json:"error,omitempty"`
}

type Stats struct {
	URL           string  `json:"url"`
	UptimePercent float64 `json:"uptimePercent"`
	TotalChecks   int     `json:"totalChecks"`
	Successful    int     `json:"successful"`
	Failed        int     `json:"failed"`
	AvgResponse   float64 `json:"avgResponseTime"`
}