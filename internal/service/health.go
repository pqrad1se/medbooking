package service

import (
	"context"
	"time"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthInfo struct {
	Status      string
	DB          string
	AppName     string
	Version     string
	Environment string
	Uptime      time.Duration
}

type HealthService struct {
	db        Pinger
	appName   string
	version   string
	env       string
	startedAt time.Time
}

func NewHealthService(db Pinger, appName, version, env string) *HealthService {
	return &HealthService{
		db:        db,
		appName:   appName,
		version:   version,
		env:       env,
		startedAt: time.Now(),
	}
}

func (s *HealthService) Check(ctx context.Context) HealthInfo {
	info := HealthInfo{
		Status:      "pass",
		DB:          "up",
		AppName:     s.appName,
		Version:     s.version,
		Environment: s.env,
		Uptime:      time.Since(s.startedAt),
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		info.Status = "fail"
		info.DB = "down"
	}
	return info
}
