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

import "github.com/tdrn-org/go-config-toml"

type HuebridgeConfig struct {
	Enabled    bool                `toml:"enabled"`
	LocationID string              `toml:"location_id"`
	Address    string              `toml:"address"`
	BridgeID   string              `toml:"bridge_id"`
	Login      string              `toml:"login"`
	Timeout    config.DurationSpec `toml:"timeout"`
}
