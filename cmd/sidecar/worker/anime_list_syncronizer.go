package worker

import (
	"log/slog"

	"github.com/flaksp/anime365-sidecar/cmd/sidecar/config"
	"github.com/flaksp/anime365-sidecar/internal/mylist"
	"github.com/flaksp/anime365-sidecar/pkg/backgroundworker"
	"go.uber.org/fx"
)

var AnimeListSyncronizer = func(
	lc fx.Lifecycle,
	logger *slog.Logger,
	config *config.Env,
	myListService *mylist.Service,
) {
	worker := backgroundworker.New(
		"anime-list-syncronizer",
		config.ScanIdleInterval,
		myListService.LoadFromAnime365,
		logger,
	)

	worker.Register(lc)
}
