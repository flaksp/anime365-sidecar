package anime365client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flaksp/anime365-sidecar/pkg/anime365client/internal/api"
)

var ErrAuthenticationRequired = errors.New("authentication required")

func New(
	baseURL *url.URL,
	accessToken string,
	httpClient *http.Client,
	timeout time.Duration,
) (*Client, error) {
	apiClient, err := api.NewClientWithResponses(baseURL.JoinPath("api").String(), api.WithHTTPClient(httpClient),
		api.WithRequestEditorFn(func(_ context.Context, request *http.Request) error {
			request.Header.Set("User-Agent", "anime365-sidecar")

			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("creating Anime365 API client: %w", err)
	}

	return &Client{
		BaseURL:     baseURL,
		httpClient:  httpClient,
		timeout:     timeout,
		accessToken: accessToken,
		apiClient:   apiClient,
	}, nil
}

type Client struct {
	apiClient   *api.ClientWithResponses
	BaseURL     *url.URL
	httpClient  *http.Client
	accessToken string
	timeout     time.Duration
}

func (c *Client) GetSeries(ctx context.Context, seriesID int64) (Series, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.GetSeriesWithResponse(ctx, seriesID, &api.GetSeriesParams{
		Fields: strings.Join([]string{
			"id",
			"titles",
			"myAnimeListId",
			"myAnimeListScore",
			"genres",
			"isAiring",
			"year",
			"season",
			"typeTitle",
			"numberOfEpisodes",
			"episodes",
			"posterUrl",
			"descriptions",
		}, ","),
	})
	if err != nil {
		return Series{}, wrapRequestError("requesting Anime365 API", err)
	}

	var data *Series
	if response.JSON200 != nil {
		data = response.JSON200.Data
	}

	return decodeAPIResponse(response.Body, response.HTTPResponse, data)
}

func (c *Client) GetEpisode(ctx context.Context, episodeID int64) (Episode, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.GetEpisodeWithResponse(ctx, episodeID, &api.GetEpisodeParams{
		Fields: strings.Join([]string{
			"id",
			"episodeType",
			"episodeFull",
			"isActive",
			"episodeInt",
			"translations",
			"firstUploadedDateTime",
		}, ","),
	})
	if err != nil {
		return Episode{}, wrapRequestError("requesting Anime365 API", err)
	}

	var data *Episode
	if response.JSON200 != nil {
		data = response.JSON200.Data
	}

	return decodeAPIResponse(response.Body, response.HTTPResponse, data)
}

func (c *Client) GetTranslation(ctx context.Context, translationID int64) (Translation, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.GetTranslationWithResponse(ctx, translationID, &api.GetTranslationParams{
		Fields: strings.Join([]string{
			"id",
			"authorsList",
			"priority",
			"isActive",
			"typeKind",
			"typeLang",
			"activeDateTime",
		}, ","),
	})
	if err != nil {
		return Translation{}, wrapRequestError("requesting Anime365 API", err)
	}

	var data *Translation
	if response.JSON200 != nil {
		data = response.JSON200.Data
	}

	return decodeAPIResponse(response.Body, response.HTTPResponse, data)
}

func (c *Client) GetTranslationEmbed(ctx context.Context, translationID int64) (TranslationEmbed, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.GetTranslationEmbedWithResponse(ctx, translationID, &api.GetTranslationEmbedParams{
		AccessToken: c.accessToken,
	})
	if err != nil {
		return TranslationEmbed{}, wrapRequestError("requesting Anime365 API", err)
	}

	var data *TranslationEmbed
	if response.JSON200 != nil {
		data = response.JSON200.Data
	}

	return decodeAPIResponse(response.Body, response.HTTPResponse, data)
}

func (c *Client) GetMe(ctx context.Context) (Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.GetMeWithResponse(ctx, &api.GetMeParams{AccessToken: c.accessToken})
	if err != nil {
		return Profile{}, wrapRequestError("requesting Anime365 profile", err)
	}

	var data *Profile
	if response.JSON200 != nil {
		data = response.JSON200.Data
	}

	profile, err := decodeAPIResponse(response.Body, response.HTTPResponse, data)
	if err != nil {
		return Profile{}, err
	}

	if !profile.IsLogined {
		return Profile{}, ErrAuthenticationRequired
	}

	return profile, nil
}

func (c *Client) GetAnimeList(ctx context.Context) ([]AnimeListItem, error) {
	const pageSize = 100

	var items []AnimeListItem

	for offset := 0; ; {
		page, err := c.getAnimeListPage(ctx, pageSize, offset)
		if err != nil {
			return nil, fmt.Errorf("loading Anime365 anime list at offset %d: %w", offset, err)
		}

		items = append(items, page...)
		if len(page) < pageSize {
			return items, nil
		}

		offset += len(page)
	}
}

func (c *Client) getAnimeListPage(ctx context.Context, limit int, offset int) ([]AnimeListItem, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.GetAnimeListWithResponse(ctx, &api.GetAnimeListParams{
		AccessToken: c.accessToken,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		return nil, wrapRequestError("requesting Anime365 anime list", err)
	}

	var data *[]AnimeListItem
	if response.JSON200 != nil && response.JSON200.Data != nil {
		data = &response.JSON200.Data
	}

	return decodeAPIResponse(response.Body, response.HTTPResponse, data)
}

func (c *Client) MarkTranslationAsWatched(ctx context.Context, translationID int64) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	response, err := c.apiClient.MarkTranslationAsWatchedWithResponse(
		ctx,
		translationID,
		&api.MarkTranslationAsWatchedParams{
			AccessToken: c.accessToken,
		},
	)
	if err != nil {
		return wrapRequestError("marking Anime365 translation as watched", err)
	}

	result, err := decodeAPIResponse(response.Body, response.HTTPResponse, response.JSON200)
	if err != nil {
		return err
	}

	if int64(result.Data.TranslationID) != translationID {
		return errors.New("unexpected translation ID in Anime365 watched response")
	}

	return nil
}

func (c *Client) GetSubtitles(ctx context.Context, subtitlesURL *url.URL) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, subtitlesURL.String(), nil)
	if err != nil {
		return nil, wrapRequestError("creating Anime365 subtitles request", err)
	}

	request.Header.Set("User-Agent", "anime365-sidecar")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, wrapRequestError("requesting Anime365 subtitles", err)
	}
	defer response.Body.Close() //nolint:errcheck // Closing a read-only response cannot change the download result.

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("requesting Anime365 subtitles: %s", response.Status)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("reading Anime365 subtitles: %w", err)
	}

	return body, nil
}

func wrapRequestError(operation string, err error) error {
	// net/http includes the request URL (and its access_token query parameter) in errors.
	if urlError, ok := errors.AsType[*url.Error](err); ok {
		err = urlError.Err
	}

	return fmt.Errorf("%s: %w", operation, err)
}

func decodeAPIResponse[T any](body []byte, response *http.Response, data *T) (T, error) {
	var (
		zero         T
		wrappedError api.Error
	)
	if err := json.Unmarshal(body, &wrappedError); err == nil && wrappedError.Error.Code != 0 {
		return zero, &APIError{Code: wrappedError.Error.Code, Message: wrappedError.Error.Message}
	}
	// Preserve support for the legacy unwrapped API error format.
	var apiError APIError
	if err := json.Unmarshal(body, &apiError); err == nil && apiError.Code != 0 {
		return zero, &apiError
	}

	if response.StatusCode != http.StatusOK {
		return zero, &APIError{Code: response.StatusCode, Message: response.Status}
	}

	if data == nil {
		return zero, errors.New("empty data field in Anime365 API response")
	}

	return *data, nil
}
