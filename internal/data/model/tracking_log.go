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

package model

import (
	"context"
	_ "embed"
	"time"

	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/domain/tracking"
)

type TrackingLog struct {
	UserID    string  `db:"user_id"`
	Lat       float64 `db:"lat"`
	Lon       float64 `db:"lon"`
	POI       string  `db:"poi"`
	Event     string  `db:"event"`
	Timestamp int64   `db:"timestamp"`
}

//go:embed tracking_log.delete_by_poi_event.sql
var deleteTrackingLogByPOIAndEventSQL string

//go:embed tracking_log.insert.sql
var insertTrackingLogSQL string

func UpsertTrackingLog(ctx context.Context, tx *database.Tx, userID string, log *tracking.UserLog) (*TrackingLog, error) {
	l := &TrackingLog{
		UserID:    userID,
		Lat:       log.Latitude,
		Lon:       log.Longitude,
		POI:       log.POI,
		Event:     string(log.Event),
		Timestamp: database.Time2DB(log.Timestamp),
	}
	err := tx.ExecTx(ctx, deleteTrackingLogByPOIAndEventSQL, l.UserID, l.POI, l.Event)
	if err != nil {
		return nil, err
	}
	err = tx.ExecTx(ctx, insertTrackingLogSQL, l.UserID, l.Lat, l.Lon, l.POI, l.Event, l.Timestamp)
	if err != nil {
		return nil, err
	}
	return l, nil
}

//go:embed tracking_log.select.sql
var selectTrackingLogsSQL string

func SelectCurrentTrackingLog(ctx context.Context, tx *database.Tx, userID string) (*TrackingLog, error) {
	row, err := tx.QueryRowTx(ctx, selectTrackingLogsSQL, userID)
	if err != nil {
		return nil, err
	}
	log := &TrackingLog{
		UserID: userID,
	}
	err = database.ScanRow(row, log, "lat", "lon", "poi", "event", "timestamp")
	if database.NoRows(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return log, nil
}

func SelectRecentTrackingLogs(ctx context.Context, tx *database.Tx, userID string) ([]*TrackingLog, error) {
	rows, err := tx.QueryTx(ctx, selectTrackingLogsSQL, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := make([]*TrackingLog, 0)
	for rows.Next() {
		log := &TrackingLog{
			UserID: userID,
		}
		err = database.Scan(rows, log)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

//go:embed tracking_log.delete_by_timestamp.sql
var deleteTrackingLogByTimestampSQL string

func DeleteTrackingLogsByTimestamp(ctx context.Context, tx *database.Tx, userID string, timestamp time.Time) error {
	return tx.ExecTx(ctx, deleteTrackingLogByTimestampSQL, userID, database.Time2DB(timestamp))
}

//go:embed tracking_log.delete.sql
var deleteTrackingLogsSQL string

func DeleteTrackingLogs(ctx context.Context, tx *database.Tx, userID string) error {
	return tx.ExecTx(ctx, deleteTrackingLogsSQL, userID)
}
