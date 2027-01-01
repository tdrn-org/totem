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

package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/domain/tracking"
)

type UserTracker struct {
	host   Host
	logger *slog.Logger
}

func NewUserTracker(host Host) *UserTracker {
	return &UserTracker{
		host:   host,
		logger: slog.With("application", "userTracker"),
	}
}

func (t *UserTracker) LogTracking(ctx context.Context, login, password string, lat, lon float64, timestamp time.Time, poi bool) error {
	err := t.host.DataStore().Atomic(ctx, func(ctx context.Context, tx *database.Tx) error {
		user, err := t.host.DataStore().GetUserByTrackingLogin(ctx, login)
		if err != nil {
			return err
		}
		err = user.CheckTrackingPassword(password)
		if err != nil {
			return err
		}
		log := &tracking.UserLog{
			Latitude:  lat,
			Longitude: lon,
			Timestamp: timestamp,
		}
		matchingPOI, err := t.host.DataStore().MatchPOI(ctx, login, lat, lon)
		if err != nil {
			return err
		}
		if matchingPOI != nil {
			log.POI = matchingPOI.Name
		}
		currentLog, err := t.host.DataStore().GetCurrentTrackingLog(ctx, user)
		if err != nil {
			return err
		}
		updated := log.Update(currentLog)
		if !updated {
			return nil
		}
		if log.Event != tracking.EventNone {
			t.host.NotificationService().NotifyTrackingTransition(ctx, user, log)
		}
		return t.host.DataStore().LogTracking(ctx, user, log)
	})
	if err != nil {
		return err
	}
	return nil
}
