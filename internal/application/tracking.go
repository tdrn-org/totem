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

package application

import (
	"context"
	"log/slog"
	"time"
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
	matchingPOI, err := t.host.DataStore().MatchPOI(ctx, login, lat, lon)
	if err != nil {
		return err
	}
	poiName := ""
	if matchingPOI != nil {
		poiName = matchingPOI.Name
	}
	err = t.host.DataStore().LogTracking(ctx, login, password, lat, lon, poiName, timestamp)
	if err != nil {
		return err
	}
	// TODO: Send notifications
	return nil
}
