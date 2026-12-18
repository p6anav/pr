package handler

import (
	"github.com/aurex/projectsphere/internal/config"
	"github.com/aurex/projectsphere/internal/repository"
	"github.com/aurex/projectsphere/internal/service"
)

type Handler struct {
	Cfg *config.Config
	R   *repository.Repo
	S   *service.Service
}
