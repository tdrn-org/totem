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

package weather

import (
	"context"
	"time"

	"github.com/tdrn-org/totem/internal/domain"
)

type WeatherUnits struct {
	TemperatureUnit   string
	PrecipitationUnit string
	WindSpeedUnit     string
}

type WeatherCondition struct {
	Code int
	Name string
	Icon string
}

type Weather struct {
	WeatherUnits
	Time                time.Time
	Temperature         float32
	ApparentTemperature float32
	Humidity            float32
	WindDirection       float32
	Precipitation       float32
	WindSpeed           float32
	WindGusts           float32
	Condition           WeatherCondition
	IsDay               bool
}

type DailyWeather struct {
	WeatherUnits
	Time                   time.Time
	TemperatureMin         float32
	TemperatureMax         float32
	ApparentTemperatureMin float32
	ApparentTemperatureMax float32
	WindDirectionDominant  float32
	PrecipitationSum       float32
	WindSpeedMax           float32
	WindGustsMax           float32
	Condition              WeatherCondition
}

type WeatherService interface {
	QueryCurrentWeather(ctx context.Context, location domain.Coordinates) (*Weather, error)
	QueryUpcomingWeather(ctx context.Context, location domain.Coordinates) ([]*Weather, error)
	Query24hWeather(ctx context.Context, location domain.Coordinates) ([]*Weather, error)
	Query7dWeather(ctx context.Context, location domain.Coordinates) ([]*DailyWeather, error)
}
