package service

import (
	"context"
	"time"
)

type HealthInfo struct {
	Status      string
	AppName     string
	Version     string
	Environment string
	Uptime      time.Duration
}

type HealthService struct {
	appName   string
	version   string
	env       string
	startedAt time.Time
}

func NewHealthService(appName, version, env string) *HealthService {
	return &HealthService{
		appName:   appName,
		version:   version,
		env:       env,
		startedAt: time.Now(),
	}
}

func (s *HealthService) Check(ctx context.Context) HealthInfo {
	return HealthInfo{
		Status:      "pass",
		AppName:     s.appName,
		Version:     s.version,
		Environment: s.env,
		Uptime:      time.Since(s.startedAt),
	}
}
