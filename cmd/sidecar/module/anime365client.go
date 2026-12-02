package module

import (
	"net/http"
	"time"

	"github.com/flaksp/anime365-sidecar/cmd/sidecar/config"
	"github.com/flaksp/anime365-sidecar/pkg/anime365client"
)

var Anime365Client = func(config *config.Env) (*anime365client.Client, error) {
	return anime365client.New(
		config.Anime365BaseURL,
		config.Anime365AccessToken,
		&http.Client{
			// A redirect can leak the access_token query parameter in the Referer header.
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		5*time.Second,
	)
}
