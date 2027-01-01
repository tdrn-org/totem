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

	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/coords"
	"github.com/tdrn-org/totem/internal/domain/tracking"
)

type TrackingPOI struct {
	UserID string  `db:"user_id"`
	Lat    float64 `db:"lat"`
	LatMin float64 `db:"lat_min"`
	LatMax float64 `db:"lat_max"`
	Lon    float64 `db:"lon"`
	LonMin float64 `db:"lon_min"`
	LonMax float64 `db:"lon_max"`
	Name   string  `db:"name"`
}

//go:embed tracking_poi.insert.sql
var insertTrackingPOISQL string

func InsertTrackingPOI(ctx context.Context, tx *database.Tx, userID string, poi *tracking.UserPOI) (*TrackingPOI, error) {
	box := coords.GetBoundingBox(poi.Lat, poi.Lon, poi.RadiusKM)
	box.Normalize()
	p := &TrackingPOI{
		UserID: userID,
		Lat:    poi.Lat,
		LatMin: box.LatMin,
		LatMax: box.LatMax,
		Lon:    poi.Lon,
		LonMin: box.LonMin,
		LonMax: box.LonMax,
		Name:   poi.Name,
	}
	err := tx.ExecTx(ctx, insertTrackingPOISQL,
		p.UserID,
		p.Lat,
		p.LatMin,
		p.LatMax,
		p.Lon,
		p.LonMin,
		p.LonMax,
		p.Name)
	if err != nil {
		return nil, err
	}
	return p, nil
}

//go:embed tracking_poi.select.sql
var selectTrackingPOIsSQL string

func SelectTrackingPOIs(ctx context.Context, tx *database.Tx, userID string) ([]*TrackingPOI, error) {
	rows, err := tx.QueryTx(ctx, selectTrackingPOIsSQL, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pois := make([]*TrackingPOI, 0)
	for rows.Next() {
		poi := &TrackingPOI{
			UserID: userID,
		}
		err = database.Scan(rows, poi)
		if err != nil {
			return nil, err
		}
		pois = append(pois, poi)
	}
	return pois, nil
}

//go:embed tracking_poi.select_by_coords.sql
var selectTrackingPOIsByCoordsSQL string

func SelectTrackingPOIsByCoords(ctx context.Context, tx *database.Tx, userID string, lat, lon float64) ([]*TrackingPOI, error) {
	rows, err := tx.QueryTx(ctx, selectTrackingPOIsByCoordsSQL, userID, lat, lon)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pois := make([]*TrackingPOI, 0)
	for rows.Next() {
		poi := &TrackingPOI{
			UserID: userID,
		}
		err = database.Scan(rows, poi)
		if err != nil {
			return nil, err
		}
		pois = append(pois, poi)
	}
	return pois, nil
}

//go:embed tracking_poi.delete_by_name.sql
var deleteTrackingPOIByNameSQL string

func DeleteTrackingPOIByName(ctx context.Context, tx *database.Tx, userID string, name string) error {
	return tx.ExecTx(ctx, deleteTrackingPOIByNameSQL, userID, name)
}

//go:embed tracking_poi.delete.sql
var deleteTrackingPOIsSQL string

func DeleteTrackingPOIs(ctx context.Context, tx *database.Tx, userID string) error {
	return tx.ExecTx(ctx, deleteTrackingPOIsSQL, userID)
}
