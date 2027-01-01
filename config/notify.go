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

package config

import (
	"github.com/tdrn-org/go-config-toml"
	"github.com/tdrn-org/go-jobticker"
)

type NotifyConfig struct {
	MattermostURL         config.URLSpec                 `toml:"mattermost_url"`
	MattermostToken       string                         `toml:"mattermost_token"`
	ArrivalNotification   string                         `toml:"arrival_notification"`
	DepartureNotification string                         `toml:"departure_notification"`
	EnterPOINotification  string                         `toml:"enter_poi_notification"`
	LeavePOINotification  string                         `toml:"leave_poi_notification"`
	SetPOINotification    string                         `toml:"set_poi_notification"`
	PulseNotification     string                         `toml:"pulse_notification"`
	Profiles              []NotifyProfileConfig          `toml:"profile"`
	Schedules             []NotifyScheduleConfig         `toml:"schedule"`
	Messages              map[string]NotifyMessageConfig `toml:"message"`
}

type NotifyProfileConfig struct {
	Agent    string `toml:"agent"`
	Presence bool   `toml:"presence"`
}

type NotifyScheduleConfig struct {
	Agent        string                 `toml:"agent"`
	Schedule     jobticker.ScheduleSpec `toml:"schedule"`
	Cooldown     config.DurationSpec    `toml:"cooldown"`
	Notification string                 `toml:"notification"`
}

type NotifyMessageConfig struct {
	Agent   string `toml:"agent"`
	Message string `toml:"message"`
}
