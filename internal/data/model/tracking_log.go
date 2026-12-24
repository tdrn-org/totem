/*
 * Copyright 2026 Holger de Carne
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
)

type TrackingLog struct {
	UserID    string  `db:"user_id"`
	Lat       float64 `db:"lat"`
	Lon       float64 `db:"lon"`
	POI       string  `db:"poi"`
	Timestamp int64   `db:"timestamp"`
}

//go:embed tracking_log.delete_by_ts_or_poi.sql
var deleteTrackingLogByTSorPOISQL string

//go:embed tracking_log.insert.sql
var insertTrackingLogSQL string

func LogTracking(ctx context.Context, tx *database.Tx, userID string, lat, lon float64, poi string, timestamp time.Time) (*TrackingLog, error) {
	err := tx.ExecTx(ctx, deleteTrackingLogByTSorPOISQL, userID, database.Time2DB(time.Now().Add(-24*time.Hour)), poi)
	if err != nil {
		return nil, err
	}
	log := &TrackingLog{
		UserID:    userID,
		Lat:       lat,
		Lon:       lon,
		POI:       poi,
		Timestamp: database.Time2DB(timestamp),
	}
	err = tx.ExecTx(ctx, insertTrackingLogSQL, log.UserID, log.Lat, log.Lon, log.POI, log.Timestamp)
	if err != nil {
		return nil, err
	}
	return log, nil
}

//go:embed tracking_log.select.sql
var selectTrackingLogsSQL string

func SelectTrackingLogs(ctx context.Context, tx *database.Tx, userID string) ([]*TrackingLog, error) {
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

//go:embed tracking_log.delete.sql
var deleteTrackingLogsSQL string

func DeleteTrackingLogs(ctx context.Context, tx *database.Tx, userID string) error {
	return tx.ExecTx(ctx, deleteTrackingLogsSQL, userID)
}
