package mylist

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/flaksp/anime365-sidecar/internal/show"
	"github.com/flaksp/anime365-sidecar/pkg/anime365client"
)

func NewService(anime365Client *anime365client.Client, logger *slog.Logger) *Service {
	return &Service{
		anime365Client: anime365Client,
		logger:         logger,
	}
}

type Service struct {
	anime365Client *anime365client.Client
	plannedList    map[show.Anime365SeriesID]int64
	watchingList   map[show.Anime365SeriesID]int64
	droppedList    map[show.Anime365SeriesID]int64
	completedList  map[show.Anime365SeriesID]int64
	onHoldList     map[show.Anime365SeriesID]int64
	logger         *slog.Logger
	mu             sync.RWMutex
}

func (s *Service) LoadFromAnime365(ctx context.Context) error {
	items, err := s.anime365Client.GetAnimeList(ctx)
	if err != nil {
		return fmt.Errorf("loading anime list: %w", err)
	}

	plannedList := make(map[show.Anime365SeriesID]int64)
	watchingList := make(map[show.Anime365SeriesID]int64)
	droppedList := make(map[show.Anime365SeriesID]int64)
	completedList := make(map[show.Anime365SeriesID]int64)
	onHoldList := make(map[show.Anime365SeriesID]int64)

	for _, item := range items {
		showID := show.Anime365SeriesID(item.SeriesID)
		episodesWatched := int64(item.Episodes)

		switch item.Status {
		case anime365client.AnimeListStatusPlanned:
			plannedList[showID] = episodesWatched
		case anime365client.AnimeListStatusWatching, anime365client.AnimeListStatusRewatching:
			watchingList[showID] = episodesWatched
		case anime365client.AnimeListStatusDropped:
			droppedList[showID] = episodesWatched
		case anime365client.AnimeListStatusCompleted:
			completedList[showID] = episodesWatched
		case anime365client.AnimeListStatusOnHold:
			onHoldList[showID] = episodesWatched
		}
	}

	s.mu.Lock()
	s.plannedList = plannedList
	s.watchingList = watchingList
	s.droppedList = droppedList
	s.completedList = completedList
	s.onHoldList = onHoldList
	s.mu.Unlock()

	s.logger.InfoContext(ctx,
		"Successfully loaded anime lists from Anime 365",
		slog.Int("planned", len(plannedList)),
		slog.Int("watching", len(watchingList)),
		slog.Int("dropped", len(droppedList)),
		slog.Int("completed", len(completedList)),
		slog.Int("on_hold", len(onHoldList)),
	)

	return nil
}

func (s *Service) GetLastWatchedEpisodeNumber(showID show.Anime365SeriesID) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if episodeNumber, ok := s.plannedList[showID]; ok {
		return episodeNumber
	}

	if episodeNumber, ok := s.watchingList[showID]; ok {
		return episodeNumber
	}

	if episodeNumber, ok := s.droppedList[showID]; ok {
		return episodeNumber
	}

	if episodeNumber, ok := s.completedList[showID]; ok {
		return episodeNumber
	}

	if episodeNumber, ok := s.onHoldList[showID]; ok {
		return episodeNumber
	}

	return 0
}

func (s *Service) GetWatchingList() map[show.Anime365SeriesID]int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.watchingList
}

func (s *Service) IsCompletedDroppedOrNotInList(showID show.Anime365SeriesID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// All lists are populated together after a successful sync, including empty lists.
	if s.plannedList == nil {
		return false
	}

	_, completed := s.completedList[showID]
	_, dropped := s.droppedList[showID]
	_, planned := s.plannedList[showID]
	_, watching := s.watchingList[showID]
	_, onHold := s.onHoldList[showID]

	return completed || dropped || (!planned && !watching && !onHold)
}

func (s *Service) GetPlannedList() map[show.Anime365SeriesID]int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.plannedList
}
