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

package rest

type OwnTracksPayload struct {
	Type  string              `json:"_type"`
	IOS   *OwnTracksStatusIOS `json:"iOS,omitempty"`
	Topic string              `json:"topic"`
}

type OwnTracksStatusIOS struct {
	DeviceSystemName                         string `json:"deviceSystemName"`
	LocaleUsesMetricSystem                   bool   `json:"localeUsesMetricSystem"`
	LocationManagerAuthorizationStatus       string `json:"locationManagerAuthorizationStatus"`
	MotionActivityManagerIsActivityAvailable bool   `json:"motionActivityManagerIsActivityAvailable"`
	AltimeterIsRelativeAltitudeAvailable     bool   `json:"altimeterIsRelativeAltitudeAvailable"`
	NoMap                                    int    `json:"noMap"`
	PedometerIsDistanceAvailable             bool   `json:"pedometerIsDistanceAvailable"`
	DeviceIdentifierForVendor                string `json:"deviceIdentifierForVendor"`
	NoRevgeo                                 int    `json:"noRevgeo"`
	DeviceSystemVersion                      string `json:"deviceSystemVersion"`
	Locale                                   string `json:"locale"`
	PedometerIsFloorCountingAvailable        bool   `json:"pedometerIsFloorCountingAvailable"`
	AltimeterAuthorizationStatus             string `json:"altimeterAuthorizationStatus"`
	DeviceModel                              string `json:"deviceModel"`
	DeviceUserInterfaceIdiom                 string `json:"deviceUserInterfaceIdiom"`
	MotionActivityManagerAuthorizationStatus string `json:"motionActivityManagerAuthorizationStatus"`
	PedometerIsStepCountingAvailable         bool   `json:"pedometerIsStepCountingAvailable"`
	Version                                  string `json:"version"`
	BackgroundRefreshStatus                  string `json:"backgroundRefreshStatus"`
}
