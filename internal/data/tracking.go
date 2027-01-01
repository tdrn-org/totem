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

package data

import (
	"context"
	"time"

	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/coords"
	"github.com/tdrn-org/totem/internal/data/model"
	"github.com/tdrn-org/totem/internal/domain"
	"github.com/tdrn-org/totem/internal/domain/tracking"
)

func (s *Store) MatchPOI(ctx context.Context, login string, lat, lon float64) (*tracking.UserPOI, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	user, err := model.SelectUserByTrackingLogin(txCtx, tx, login)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil
	}
	pois, err := model.SelectTrackingPOIsByCoords(ctx, tx, user.ID, lat, lon)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	if len(pois) == 0 {
		return nil, nil
	}
	return s.model2UserPOI(pois[0], lat, lon), nil
}

func (s *Store) model2UserPOI(storePOI *model.TrackingPOI, lat, lon float64) *tracking.UserPOI {
	return &tracking.UserPOI{
		Lat:      storePOI.Lat,
		Lon:      storePOI.Lon,
		RadiusKM: coords.DistanceKM(lat, lon, storePOI.Lat, storePOI.Lon),
		Name:     storePOI.Name,
	}
}

func (s *Store) LogTracking(ctx context.Context, user *domain.User, log *tracking.UserLog) error {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	err = model.DeleteTrackingLogsByTimestamp(txCtx, tx, user.ID, time.Now().Add(-24*time.Hour))
	if err != nil {
		return err
	}
	_, err = model.UpsertTrackingLog(txCtx, tx, user.ID, log)
	if err != nil {
		return err
	}

	return tx.CommitTx(txCtx)
}

func (s *Store) GetCurrentTrackingLog(ctx context.Context, user *domain.User) (*tracking.UserLog, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeLog, err := model.SelectCurrentTrackingLog(txCtx, tx, user.ID)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	return s.model2UserLog(storeLog), nil
}

func (s *Store) model2UserLog(storeLog *model.TrackingLog) *tracking.UserLog {
	if storeLog == nil {
		return nil
	}
	return &tracking.UserLog{
		Latitude:  storeLog.Lat,
		Longitude: storeLog.Lon,
		POI:       storeLog.POI,
		Event:     tracking.Event(storeLog.Event),
		Timestamp: database.DB2Time(storeLog.Timestamp),
	}
}

func (s *Store) GetRecentTrackingLogs(ctx context.Context, user *domain.User) ([]*tracking.UserLog, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeLogs, err := model.SelectRecentTrackingLogs(txCtx, tx, user.ID)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	return s.model2UserLogs(storeLogs), nil
}

func (s *Store) model2UserLogs(storeLogs []*model.TrackingLog) []*tracking.UserLog {
	if len(storeLogs) == 0 {
		return nil
	}
	logs := make([]*tracking.UserLog, 0, len(storeLogs))
	for _, storeLog := range storeLogs {
		logs = append(logs, s.model2UserLog(storeLog))
	}
	return logs
}
