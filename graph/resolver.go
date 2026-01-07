package graph

import (
	"application/app/repositories"
	"application/config"
	"time"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	repo       *repositories.RepositoryContext
	cfg        *config.Config
	startTime  time.Time
	appVersion string
	context    string
}

func NewResolver(startTime time.Time, appVersion string, cfg *config.Config, repo *repositories.RepositoryContext) *Resolver {
	return &Resolver{
		cfg:        cfg,
		repo:       repo,
		startTime:  startTime,
		appVersion: appVersion,
	}
}
