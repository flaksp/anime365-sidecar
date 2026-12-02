package startup

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/flaksp/anime365-sidecar/pkg/anime365client"
)

var AuthenticateAnime365 = func(logger *slog.Logger, client *anime365client.Client) error {
	ctx := context.Background()

	profile, err := client.GetMe(ctx)
	if err != nil {
		return fmt.Errorf("authenticating with Anime365 using SIDECAR_ANIME365_ACCESS_TOKEN: %w", err)
	}

	logger.InfoContext(
		ctx,
		"Authenticated with Anime 365",
		slog.String("profile_name", profile.Name),
		slog.Int64("profile_id", profile.ID),
	)

	return nil
}
