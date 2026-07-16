package app

import (
	"fmt"

	"whatssend/internal/config"
	"whatssend/internal/web"
	"whatssend/internal/whatsapp"
)

type App struct {
	cfg    *config.Config
	server *web.Server
	wa     *whatsapp.Client
}

func New(configPath string) (*App, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	wa, err := whatsapp.New()
	if err != nil {
		return nil, err
	}

	server := web.New(wa)

	return &App{
		cfg:    cfg,
		server: server,
		wa:     wa,
	}, nil
}

func (a *App) Run() error {
	if err := a.wa.Connect(); err != nil {
		return err
	}

	addr := fmt.Sprintf("%s:%d", a.cfg.Server.Host, a.cfg.Server.Port)
	return a.server.ListenAndServe(addr)
}
