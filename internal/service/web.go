package service

import (
	"context"
	"sync"

	"app.ddd/internal/adapter/config"
	"app.ddd/internal/adapter/sqlite"
	"app.ddd/internal/app"
)

type WebRuntime struct {
	App       *app.Application
	closeOnce sync.Once
	closeErr  error
	closeFn   func() error
}

func (r *WebRuntime) Close() error {
	r.closeOnce.Do(func() {
		if r.closeFn != nil {
			r.closeErr = r.closeFn()
		}
	})
	return r.closeErr
}

func OpenWeb(ctx context.Context, cfg config.Config) (*WebRuntime, error) {
	if err := sqlite.Migrate(cfg.Database.Path); err != nil {
		return nil, err
	}

	db, err := sqlite.Open(cfg.Database.Path)
	if err != nil {
		return nil, err
	}

	if cfg.Seed.Enabled {
		if err := sqlite.Seed(ctx, db); err != nil {
			_ = db.Close()
			return nil, err
		}
	}

	return &WebRuntime{
		App:     NewApp(sqlite.NewUserRepository(db)),
		closeFn: db.Close,
	}, nil
}
