package startup

import (
	"context"

	"github.com/flaksp/anime365-sidecar/internal/mylist"
)

var LoadListFromAnime365 = func(myListService *mylist.Service) error {
	return myListService.LoadFromAnime365(context.Background())
}
