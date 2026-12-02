package anime365client

import "github.com/flaksp/anime365-sidecar/pkg/anime365client/internal/api"

type (
	Series           = api.Series
	Episode          = api.Episode
	Translation      = api.Translation
	TranslationEmbed = api.TranslationEmbed
	Profile          = api.User
	AnimeListItem    = api.AnimeListEntry
)

const (
	TranslationKindSub   = "sub"
	TranslationKindVoice = "voice"
	TranslationKindRaw   = "raw"
)

const (
	AnimeListStatusPlanned    = api.Planned
	AnimeListStatusWatching   = api.Watching
	AnimeListStatusRewatching = api.Rewatching
	AnimeListStatusCompleted  = api.Completed
	AnimeListStatusOnHold     = api.OnHold
	AnimeListStatusDropped    = api.Dropped
)
