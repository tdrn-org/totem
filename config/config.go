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
	_ "embed"

	"github.com/tdrn-org/go-config-toml"
	databaseconfig "github.com/tdrn-org/go-database/config"
	httpserverconfig "github.com/tdrn-org/go-httpserver/config"
	logconfig "github.com/tdrn-org/go-log/config"
)

type Config struct {
	Logging   logconfig.LoggingConfig       `toml:"logging"`
	Server    httpserverconfig.ServerConfig `toml:"server"`
	Store     databaseconfig.DriverConfig   `toml:"store"`
	Notify    NotifyConfig                  `toml:"notify"`
	Locations []LocationConfig              `toml:"location"`
	Services  struct {
		FritzboxServices  []FritzboxConfig  `toml:"fritzbox"`
		HuebridgeServices []HuebridgeConfig `toml:"huebridge"`
		JellyfinServices  []JellyfinConfig  `toml:"jellyfin"`
		OpenMeteoConfig   OpenMeteoConfig   `toml:"open_meteo"`
	} `toml:"service"`
}

//go:embed defaults.toml
var defaultsData []byte

func Default() (*Config, error) {
	return config.Defaults(&Config{}, defaultsData)
}

func Load(path string, strict bool) (*Config, error) {
	return config.Load(&Config{}, path, defaultsData, strict)
}
