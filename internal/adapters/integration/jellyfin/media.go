/*
 * Copyright (c) 2026-2027 Holger de Carne
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package jellyfin

import (
	"context"
	"fmt"
	"net/http"

	jellyfinapi "github.com/sj14/jellyfin-go/api"
	"github.com/tdrn-org/totem/internal/domain/media"
)

var includePlaylists []jellyfinapi.BaseItemKind = []jellyfinapi.BaseItemKind{jellyfinapi.BASEITEMKIND_PLAYLIST}
var includeAudio []jellyfinapi.BaseItemKind = []jellyfinapi.BaseItemKind{jellyfinapi.BASEITEMKIND_AUDIO}
var includeAudioAndRelated []jellyfinapi.BaseItemKind = []jellyfinapi.BaseItemKind{jellyfinapi.BASEITEMKIND_AUDIO, jellyfinapi.BASEITEMKIND_MUSIC_ALBUM, jellyfinapi.BASEITEMKIND_MUSIC_ARTIST}

var filterIsPlayed []jellyfinapi.ItemFilter = []jellyfinapi.ItemFilter{jellyfinapi.ITEMFILTER_IS_PLAYED}

func (s *jellyfinService) ListPlaylists(ctx context.Context) ([]*media.PlaylistSummary, error) {
	apiResponse, httpResponse, err := s.apiClient.LibraryAPI.
		GetItems(ctx).
		UserId(s.config.UserID()).
		IncludeItemTypes(includePlaylists).
		Recursive(true).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'list playlists' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed command 'list playlists' via Jellyfin (status: %s)", httpResponse.Status)
	}
	playlists := make([]*media.PlaylistSummary, 0, len(apiResponse.Items))
	for _, item := range apiResponse.Items {
		playlist := &media.PlaylistSummary{
			ID:        *item.Id,
			Name:      *item.Name.Get(),
			Duration:  ticksToDuration(item.GetRunTimeTicks()),
			ItemCount: int(item.GetChildCount()),
		}
		playlists = append(playlists, playlist)
	}
	return playlists, nil
}

func (s *jellyfinService) GetPlaylist(ctx context.Context, id string) (*media.Playlist, error) {
	apiResponse, httpResponse, err := s.apiClient.LibraryAPI.
		GetItem(ctx, id).
		UserId(s.config.UserID()).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'get playlist' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed command 'get playlist' via Jellyfin (status: %s)", httpResponse.Status)
	}
	mediaItems, err := s.getPlaylistItems(ctx, id)
	if err != nil {
		return nil, err
	}
	playlist := &media.Playlist{
		ID:        *apiResponse.Id,
		Name:      apiResponse.GetName(),
		Duration:  ticksToDuration(apiResponse.GetRunTimeTicks()),
		ItemCount: len(mediaItems),
		Items:     mediaItems,
	}
	return playlist, nil
}

func (s *jellyfinService) getPlaylistItems(ctx context.Context, id string) ([]*media.MediaItem, error) {
	apiResponse, httpResponse, err := s.apiClient.PlaylistAPI.
		GetPlaylistItems(ctx, id).
		UserId(s.config.UserID()).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'get playlist items' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed command 'get playlist items' via Jellyfin (status: %s)", httpResponse.Status)
	}
	mediaItems := make([]*media.MediaItem, 0, len(apiResponse.Items))
	for _, item := range apiResponse.Items {
		mediaItem := &media.MediaItem{
			ID:       *item.Id,
			Name:     *item.Name.Get(),
			Type:     string(*item.Type),
			Artists:  item.Artists,
			Album:    *item.Album.Get(),
			Duration: ticksToDuration(item.GetRunTimeTicks()),
			Genres:   item.Genres,
			// TODO: ImageURL: "",
		}
		mediaItems = append(mediaItems, mediaItem)
	}
	return mediaItems, nil
}

func (s *jellyfinService) CreatePlaylist(ctx context.Context, name string, itemIDs []string) (*media.Playlist, error) {
	apiResponse, httpResponse, err := s.apiClient.PlaylistAPI.
		CreatePlaylist(ctx).
		UserId(s.config.UserID()).
		Name(name).
		Ids(itemIDs).
		MediaType(jellyfinapi.MEDIATYPE_AUDIO).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'create playlist' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed command 'create playlist' via Jellyfin (status: %s)", httpResponse.Status)
	}
	return s.GetPlaylist(ctx, *apiResponse.Id)
}

func (s *jellyfinService) AddToPlaylist(ctx context.Context, playlistID string, itemIDs []string) (*media.Playlist, error) {
	httpResponse, err := s.apiClient.PlaylistAPI.
		AddItemToPlaylist(ctx, playlistID).
		UserId(s.config.UserID()).
		Ids(itemIDs).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'add to playlist' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK && httpResponse.StatusCode != http.StatusNoContent {
		return nil, fmt.Errorf("failed command 'add to playlist' via Jellyfin (status: %s)", httpResponse.Status)
	}
	return s.GetPlaylist(ctx, playlistID)
}

func (s *jellyfinService) RemoveFromPlaylist(ctx context.Context, playlistID string, itemIDs []string) (*media.Playlist, error) {
	httpResponse, err := s.apiClient.PlaylistAPI.
		RemoveItemFromPlaylist(ctx, playlistID).
		EntryIds(itemIDs).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'remove from playlist' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK && httpResponse.StatusCode != http.StatusNoContent {
		return nil, fmt.Errorf("failed command 'remove from playlist' via Jellyfin (status: %s)", httpResponse.Status)
	}
	return s.GetPlaylist(ctx, playlistID)
}

func (s *jellyfinService) SearchItems(ctx context.Context, query string, genres []string, limit int) ([]*media.MediaItem, error) {
	apiResponse, httpResponse, err := s.apiClient.LibraryAPI.
		GetItems(ctx).
		UserId(s.config.UserID()).
		IncludeItemTypes(includeAudioAndRelated).
		Fields([]jellyfinapi.ItemFields{jellyfinapi.ITEMFIELDS_GENRES}).
		Genres(genres).
		SearchTerm(query).
		Recursive(true).
		Limit(int32(limit)).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'search items' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed command 'search items' via Jellyfin (status: %s)", httpResponse.Status)
	}
	mediaItems := make([]*media.MediaItem, 0, len(apiResponse.Items))
	for _, item := range apiResponse.Items {
		mediaItem := &media.MediaItem{
			ID:       *item.Id,
			Name:     item.GetName(),
			Type:     string(item.GetType()),
			Artists:  item.GetArtists(),
			Album:    item.GetAlbum(),
			Duration: ticksToDuration(item.GetRunTimeTicks()),
			Genres:   item.GetGenres(),
			// TODO: ImageURL: "",
		}
		mediaItems = append(mediaItems, mediaItem)
	}
	return mediaItems, nil
}

func (s *jellyfinService) GetRecentlyPlayed(ctx context.Context, limit int) ([]*media.MediaItem, error) {
	apiResponse, httpResponse, err := s.apiClient.LibraryAPI.
		GetItems(ctx).
		UserId(s.config.UserID()).
		IncludeItemTypes(includeAudio).
		Filters(filterIsPlayed).
		Recursive(true).
		SortBy([]jellyfinapi.ItemSortBy{jellyfinapi.ITEMSORTBY_DATE_PLAYED}).
		SortOrder([]jellyfinapi.SortOrder{jellyfinapi.SORTORDER_DESCENDING}).
		Limit(int32(limit)).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("failed request 'get recently played' via Jellyfin (cause: %w)", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed command 'get recently played' via Jellyfin (status: %s)", httpResponse.Status)
	}
	mediaItems := make([]*media.MediaItem, 0, len(apiResponse.Items))
	for _, item := range apiResponse.Items {
		// The Get*() accessors are nil-safe; the raw fields (item.Type,
		// item.Album.Get()) panic on entries that carry no metadata.
		mediaItem := &media.MediaItem{
			ID:       *item.Id,
			Name:     item.GetName(),
			Type:     string(item.GetType()),
			Artists:  item.GetArtists(),
			Album:    item.GetAlbum(),
			Duration: ticksToDuration(item.GetRunTimeTicks()),
			Genres:   item.GetGenres(),
			// TODO: ImageURL: "",
		}
		mediaItems = append(mediaItems, mediaItem)
	}
	return mediaItems, nil
}
