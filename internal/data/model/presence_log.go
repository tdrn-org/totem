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
	"net/netip"

	"github.com/tdrn-org/go-database"
)

type PresenceLog struct {
	UserID     string `db:"user_id"`
	LocationID string `db:"location_id"`
	Active     bool   `db:"active"`
	IP         string `db:"ip"`
	Name       string `db:"name"`
	Timestamp  int64  `db:"timestamp"`
}

//go:embed presence_log.delete_by_pk.sql
var deletePresenceLogByPKSQL string

//go:embed presence_log.insert.sql
var insertPresenceLogSQL string

func LogPresence(ctx context.Context, tx *database.Tx, userID, locationID string, active bool, ip netip.Addr, name string) (*PresenceLog, error) {
	err := tx.ExecTx(ctx, deletePresenceLogByPKSQL, userID, locationID, active)
	if err != nil {
		return nil, err
	}
	log := &PresenceLog{
		UserID:     userID,
		LocationID: locationID,
		Active:     active,
		IP:         ip.StringExpanded(),
		Name:       name,
		Timestamp:  database.Now(),
	}
	err = tx.ExecTx(ctx, insertPresenceLogSQL, log.UserID, log.LocationID, log.Active, log.IP, log.Name, log.Timestamp)
	if err != nil {
		return nil, err
	}
	return log, nil
}

//go:embed presence_log.select.sql
var selectPresenceLogsSQL string

func SelectPresenceLogs(ctx context.Context, tx *database.Tx, userID string) ([]*PresenceLog, error) {
	rows, err := tx.QueryTx(ctx, selectPresenceLogsSQL, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := make([]*PresenceLog, 0)
	for rows.Next() {
		log := &PresenceLog{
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

//go:embed presence_log.select_by_location_id.sql
var selectPresenceLogsByLocationIDSQL string

func SelectPresenceLogsByLocationID(ctx context.Context, tx *database.Tx, locationID string) ([]*PresenceLog, error) {
	rows, err := tx.QueryTx(ctx, selectPresenceLogsByLocationIDSQL, locationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := make([]*PresenceLog, 0)
	for rows.Next() {
		log := &PresenceLog{
			LocationID: locationID,
		}
		err = database.Scan(rows, log)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

//go:embed presence_log.delete.sql
var deletePresenceLogsSQL string

func DeletePresenceLogs(ctx context.Context, tx *database.Tx, userID string) error {
	return tx.ExecTx(ctx, deletePresenceLogsSQL, userID)
}
