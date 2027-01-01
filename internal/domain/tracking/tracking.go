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

package tracking

import (
	"context"
	"time"

	"github.com/tdrn-org/totem/internal/domain"
)

type Event string

const (
	EventNone  Event = ""
	EventEnter Event = "enter"
	EventLeave Event = "leave"
)

type UserLog struct {
	domain.Coordinates
	POI       string
	Event     Event
	Timestamp time.Time
}

func (l *UserLog) Update(previousLog *UserLog) bool {
	if l.POI != "" {
		if previousLog == nil || (previousLog.POI != l.POI || previousLog.Event == EventLeave) {
			// POI has changed
			l.Event = EventEnter
			return true
		} else {
			// POI unchanged
			return false
		}
	} else {
		if previousLog != nil && (previousLog.POI != "" && previousLog.Event != EventLeave) {
			// POI has been left
			l.POI = previousLog.POI
			l.Event = EventLeave
			return true
		} else {
			// Non-POI update
			l.Event = EventNone
			return true
		}
	}
}

type UserPOI struct {
	Lat      float64
	Lon      float64
	RadiusKM float64
	Name     string
}

type UserTrackingService interface {
	GetUserLogs(ctx context.Context, user *domain.User) ([]*UserLog, error)
}
