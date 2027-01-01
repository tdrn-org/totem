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

package owntracks

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"golang.org/x/crypto/nacl/secretbox"
)

type Type string

const (
	TypeBeacon        Type = "beacon"
	TypeCard          Type = "card"
	TypeCmd           Type = "cmd"
	TypeConfiguration Type = "configuration"
	TypeEncrypted     Type = "encrypted"
	TypeLocation      Type = "location"
	TypeLWT           Type = "lwt"
	TypeRequest       Type = "request"
	TypeStatus        Type = "status"
	TypeSteps         Type = "steps"
	TypeTransition    Type = "transition"
	TypeWaypoint      Type = "waypoint"
	TypeWaypoints     Type = "waypoints"
)

type Trigger string

const (
	TriggerPing             Trigger = "p"
	TriggerCircular         Trigger = "c"
	TriggerCircularFollow   Trigger = "C"
	TriggerBeacon           Trigger = "b"
	TriggerResponse         Trigger = "r"
	TriggerUser             Trigger = "u"
	TriggerTimer            Trigger = "t"
	TriggerFrequentLocation Trigger = "v"

	// Queclink trackers only
	TriggerCorner        Trigger = "o"
	TriggerMileage       Trigger = "M"
	TriggerTow           Trigger = "!"
	TriggerMotionless    Trigger = "a"
	TriggerIgnitionOn    Trigger = "i"
	TriggerIgnitionOff   Trigger = "I"
	TriggerExtPowerOff   Trigger = "e"
	TriggerExtPowerOn    Trigger = "E"
	TriggerPowerUp       Trigger = "1"
	TriggerStopCharging  Trigger = "2"
	TriggerStartCharging Trigger = "3"
	TriggerBatteryLow    Trigger = "9"
	TriggerHarshBehavior Trigger = "h"
	TriggerSpeedAlarm    Trigger = "s"
)

type TransitionTrigger string

const (
	TransitionCircular TransitionTrigger = "c"
	TransitionBeacon   TransitionTrigger = "b"
	TransitionLocation TransitionTrigger = "l"
)

type TransitionEvent string

const (
	EventEnter TransitionEvent = "enter"
	EventLeave TransitionEvent = "leave"
)

type BatteryStatus int

const (
	BatteryUnknown   BatteryStatus = 0
	BatteryUnplugged BatteryStatus = 1
	BatteryCharging  BatteryStatus = 2
	BatteryFull      BatteryStatus = 3
)

type Connectivity string

const (
	ConnWiFi    Connectivity = "w"
	ConnOffline Connectivity = "o"
	ConnMobile  Connectivity = "m"
)

type MotionActivity string

const (
	MotionStationary MotionActivity = "stationary"
	MotionWalking    MotionActivity = "walking"
	MotionRunning    MotionActivity = "running"
	MotionAutomotive MotionActivity = "automotive"
	MotionCycling    MotionActivity = "cycling"
	MotionUnknown    MotionActivity = "unknown"
)

type MonitoringMode int

const (
	MonitoringQuiet       MonitoringMode = -1
	MonitoringManual      MonitoringMode = 0
	MonitoringSignificant MonitoringMode = 1
	MonitoringMove        MonitoringMode = 2
)

type EndpointMode int

const (
	ModeMQTT EndpointMode = 0
	ModeHTTP EndpointMode = 3
)

type LocatorPriority int

const (
	PriorityHighPower     LocatorPriority = 0
	PriorityBalancedPower LocatorPriority = 1
	PriorityLowPower      LocatorPriority = 2
	PriorityNoPower       LocatorPriority = 3
)

type MQTTProtocolLevel int

const (
	MQTT3   MQTTProtocolLevel = 3
	MQTT311 MQTTProtocolLevel = 4
	MQTT5   MQTTProtocolLevel = 5
)

type Proximity int

const (
	ProximityUnknown   Proximity = 0
	ProximityImmediate Proximity = 1
	ProximityNear      Proximity = 2
	ProximityFar       Proximity = 3
)

type Action string

const (
	ActionDump             Action = "dump"
	ActionStatus           Action = "status"
	ActionReportSteps      Action = "reportSteps"
	ActionReportLocation   Action = "reportLocation"
	ActionClearWaypoints   Action = "clearWaypoints"
	ActionSetWaypoints     Action = "setWaypoints"
	ActionSetConfiguration Action = "setConfiguration"
	ActionWaypoints        Action = "waypoints"
	ActionAction           Action = "action"
	ActionResponse         Action = "response"
)

type RequestKind string

const (
	RequestTour   RequestKind = "tour"
	RequestTours  RequestKind = "tours"
	RequestUntour RequestKind = "untour"
)

type Message interface {
	MessageType() Type
}

type Header struct {
	Type  Type   `json:"_type"`
	ID    string `json:"_id,omitempty"`
	Topic string `json:"topic,omitempty"`
}

func (h Header) MessageType() Type {
	return h.Type
}

type Location struct {
	Header

	Lat *float64 `json:"lat"`
	Lon *float64 `json:"lon"`
	Tst int64    `json:"tst"`

	TID              string           `json:"tid,omitempty"`
	Acc              *int             `json:"acc,omitempty"`
	Alt              *int             `json:"alt,omitempty"`
	Batt             *int             `json:"batt,omitempty"`
	BS               *BatteryStatus   `json:"bs,omitempty"`
	COG              *int             `json:"cog,omitempty"`
	Rad              *int             `json:"rad,omitempty"`
	Trigger          Trigger          `json:"t,omitempty"`
	VAC              *int             `json:"vac,omitempty"`
	Vel              *int             `json:"vel,omitempty"`
	Pressure         *float64         `json:"p,omitempty"`
	POI              string           `json:"poi,omitempty"`
	Image            string           `json:"image,omitempty"`
	ImageName        string           `json:"imagename,omitempty"`
	Conn             Connectivity     `json:"conn,omitempty"`
	Tag              string           `json:"tag,omitempty"`
	InRegions        []string         `json:"inregions,omitempty"`
	InRIDs           []string         `json:"inrids,omitempty"`
	SSID             string           `json:"SSID,omitempty"`
	BSSID            string           `json:"BSSID,omitempty"`
	CreatedAt        int64            `json:"created_at,omitempty"`
	Monitoring       *MonitoringMode  `json:"m,omitempty"`
	MotionActivities []MotionActivity `json:"motionactivities,omitempty"`

	Queclink
}

func (l *Location) String() string {
	lat := math.NaN()
	if l.Lat != nil {
		lat = *l.Lat
	}
	lon := math.NaN()
	if l.Lon != nil {
		lon = *l.Lon
	}
	tst := time.Unix(l.Tst, 0)
	return fmt.Sprintf("%s:%.6f,%.6f (%s)", l.Type, lat, lon, tst.Format(time.RFC3339))
}

func (l *Location) Validate() error {
	switch {
	case l.Lat == nil || l.Lon == nil || l.Tst <= 0:
		return fmt.Errorf("incomplete OwnTracks location; lat, lon or tst missing")
	case *l.Lat < -90 || *l.Lat > 90 || *l.Lon < -180 || *l.Lon > 180:
		return fmt.Errorf("invalid OwnTracks location; lat or lon out of range")
	}
	return nil
}

type Queclink struct {
	Odometer *float64 `json:"odometer,omitempty"` // km
	HMC      *float64 `json:"hmc,omitempty"`
	UBatt    *float64 `json:"ubatt,omitempty"`
	UExt     *float64 `json:"uext,omitempty"`
	VIN      string   `json:"vin,omitempty"`
	IMEI     string   `json:"imei,omitempty"`
	Name     string   `json:"name,omitempty"`
	DOn      *float64 `json:"don,omitempty"`
	DOff     *float64 `json:"doff,omitempty"`
	AIV      *float64 `json:"aiv,omitempty"`
	RPM      *float64 `json:"rpm,omitempty"`
	FCon     *float64 `json:"fcon,omitempty"`
	FLvl     *float64 `json:"flvl,omitempty"`
	ANum     *int     `json:"anum,omitempty"`
	CAN      string   `json:"can,omitempty"`
	DIn1     *bool    `json:"din1,omitempty"`
	DIn2     *bool    `json:"din2,omitempty"`
	DOut1    *bool    `json:"dout1,omitempty"`
	DOut2    *bool    `json:"dout2,omitempty"`
	Ign      *bool    `json:"ign,omitempty"`
	Motion   *bool    `json:"motion,omitempty"`
	Tow      *bool    `json:"tow,omitempty"`
	Fake     *bool    `json:"fake,omitempty"`
	Sens     *bool    `json:"sens,omitempty"`
	Sent     int64    `json:"sent,omitempty"`
	MCC      *int     `json:"mcc,omitempty"`
	MNC      *int     `json:"mnc,omitempty"`
	LAC      string   `json:"lac,omitempty"`
	CID      string   `json:"cid,omitempty"`
	NMDS     *bool    `json:"nmds,omitempty"`
	RIT      *int     `json:"rit,omitempty"`
	RTy      *int     `json:"rty,omitempty"`
	RecID    *int     `json:"rid,omitempty"`
	MST      *int     `json:"mst,omitempty"`
	Count    string   `json:"count,omitempty"`
	RawLine  string   `json:"raw_line,omitempty"`
	Counter  *int     `json:"counter,omitempty"`
	Ignored  *bool    `json:"ignored,omitempty"`
}

type LWT struct {
	Header
	Tst int64 `json:"tst"`
}

type Waypoint struct {
	Header
	Desc  string   `json:"desc"`
	Tst   int64    `json:"tst"`
	Lat   *float64 `json:"lat,omitempty"`
	Lon   *float64 `json:"lon,omitempty"`
	Rad   *int     `json:"rad,omitempty"`
	UUID  string   `json:"uuid,omitempty"`
	Major *int     `json:"major,omitempty"`
	Minor *int     `json:"minor,omitempty"`
	RID   string   `json:"rid,omitempty"`
}

type Waypoints struct {
	Header
	Creator   string     `json:"_creator,omitempty"`
	Waypoints []Waypoint `json:"waypoints"`
}

type Transition struct {
	Header
	WTst    int64             `json:"wtst"`
	Tst     int64             `json:"tst"`
	Acc     float64           `json:"acc"`
	Event   TransitionEvent   `json:"event"`
	Lat     *float64          `json:"lat,omitempty"`
	Lon     *float64          `json:"lon,omitempty"`
	TID     string            `json:"tid,omitempty"`
	Desc    string            `json:"desc,omitempty"`
	Trigger TransitionTrigger `json:"t,omitempty"`
	RID     string            `json:"rid,omitempty"`
}

type Configuration struct {
	Header
	Adapt                               *int               `json:"adapt,omitempty"`
	AllowRemoteLocation                 *bool              `json:"allowRemoteLocation,omitempty"`
	AllowInvalidCerts                   *bool              `json:"allowinvalidcerts,omitempty"`
	Auth                                *bool              `json:"auth,omitempty"`
	AutostartOnBoot                     *bool              `json:"autostartOnBoot,omitempty"`
	CleanSession                        *bool              `json:"cleanSession,omitempty"`
	ClientID                            *string            `json:"clientId,omitempty"`
	ClientPKCS                          *string            `json:"clientpkcs,omitempty"`
	Cmd                                 *bool              `json:"cmd,omitempty"`
	ConnectionTimeoutSeconds            *int               `json:"connectionTimeoutSeconds,omitempty"`
	Days                                *int               `json:"days,omitempty"`
	DebugLog                            *bool              `json:"debugLog,omitempty"`
	DeviceID                            *string            `json:"deviceId,omitempty"`
	Downgrade                           *int               `json:"downgrade,omitempty"`
	EncryptionKey                       *string            `json:"encryptionKey,omitempty"`
	ExtendedData                        *bool              `json:"extendedData,omitempty"`
	Host                                *string            `json:"host,omitempty"`
	HTTPHeaders                         *string            `json:"httpHeaders,omitempty"`
	IgnoreInaccurateLocations           *int               `json:"ignoreInaccurateLocations,omitempty"`
	IgnoreStaleLocations                *int               `json:"ignoreStaleLocations,omitempty"`
	Keepalive                           *int               `json:"keepalive,omitempty"`
	LocatorDisplacement                 *int               `json:"locatorDisplacement,omitempty"`
	LocatorInterval                     *int               `json:"locatorInterval,omitempty"`
	LocatorPriority                     *LocatorPriority   `json:"locatorPriority,omitempty"`
	Locked                              *bool              `json:"locked,omitempty"`
	MaxHistory                          *int               `json:"maxHistory,omitempty"`
	Mode                                *EndpointMode      `json:"mode,omitempty"`
	Monitoring                          *MonitoringMode    `json:"monitoring,omitempty"`
	MQTTProtocolLevel                   *MQTTProtocolLevel `json:"mqttProtocolLevel,omitempty"`
	NotificationLocation                *bool              `json:"notificationLocation,omitempty"`
	OpencageAPIKey                      *string            `json:"opencageApiKey,omitempty"`
	OSMTemplate                         *string            `json:"osmTemplate,omitempty"`
	OSMCopyright                        *string            `json:"osmCopyright,omitempty"`
	Passphrase                          *string            `json:"passphrase,omitempty"`
	Password                            *string            `json:"password,omitempty"`
	PegLocatorFastestIntervalToInterval *bool              `json:"pegLocatorFastestIntervalToInterval,omitempty"`
	Ping                                *int               `json:"ping,omitempty"`
	Port                                *int               `json:"port,omitempty"`
	Positions                           *int               `json:"positions,omitempty"`
	PubTopicBase                        *string            `json:"pubTopicBase,omitempty"`
	PubRetain                           *bool              `json:"pubRetain,omitempty"`
	PubQos                              *int               `json:"pubQos,omitempty"`
	Ranging                             *bool              `json:"ranging,omitempty"`
	RemoteConfiguration                 *bool              `json:"remoteConfiguration,omitempty"`
	Sub                                 *bool              `json:"sub,omitempty"`
	SubTopic                            *string            `json:"subTopic,omitempty"`
	SubQos                              any                `json:"subQos,omitempty"`
	TID                                 *string            `json:"tid,omitempty"`
	TLS                                 *bool              `json:"tls,omitempty"`
	TLSClientCrtPassword                *string            `json:"tlsClientCrtPassword,omitempty"`
	URL                                 *string            `json:"url,omitempty"`
	Username                            *string            `json:"username,omitempty"`
	WS                                  *bool              `json:"ws,omitempty"`
	Waypoints                           []Waypoint         `json:"waypoints,omitempty"`
}

type Status struct {
	Header
	IOS     *StatusIOS     `json:"iOS,omitempty"`
	Android *StatusAndroid `json:"android,omitempty"`
}

type StatusIOS struct {
	AltimeterAuthorizationStatus             string `json:"altimeterAuthorizationStatus,omitempty"`
	AltimeterIsRelativeAltitudeAvailable     *bool  `json:"altimeterIsRelativeAltitudeAvailable,omitempty"`
	BackgroundRefreshStatus                  any    `json:"backgroundRefreshStatus,omitempty"`
	DeviceIdentifierForVendor                string `json:"deviceIdentifierForVendor,omitempty"`
	DeviceModel                              string `json:"deviceModel,omitempty"`
	DeviceSystemName                         string `json:"deviceSystemName,omitempty"`
	DeviceSystemVersion                      string `json:"deviceSystemVersion,omitempty"`
	DeviceUserInterfaceIdiom                 string `json:"deviceUserInterfaceIdiom,omitempty"`
	Locale                                   string `json:"locale,omitempty"`
	LocaleUsesMetricSystem                   *bool  `json:"localeUsesMetricSystem,omitempty"`
	LocationManagerAuthorizationStatus       string `json:"locationManagerAuthorizationStatus,omitempty"`
	MotionActivityManagerAuthorizationStatus string `json:"motionActivityManagerAuthorizationStatus,omitempty"`
	MotionActivityManagerIsActivityAvailable *bool  `json:"motionActivityManagerIsActivityAvailable,omitempty"`
	NoMap                                    *int   `json:"noMap,omitempty"`
	NoRevgeo                                 *int   `json:"noRevgeo,omitempty"`
	PedometerIsDistanceAvailable             *bool  `json:"pedometerIsDistanceAvailable,omitempty"`
	PedometerIsFloorCountingAvailable        *bool  `json:"pedometerIsFloorCountingAvailable,omitempty"`
	PedometerIsStepCountingAvailable         *bool  `json:"pedometerIsStepCountingAvailable,omitempty"`
	Version                                  string `json:"version,omitempty"`
}

type StatusAndroid struct {
	Hib  *int `json:"hib,omitempty"`
	BO   *int `json:"bo,omitempty"`
	Loc  *int `json:"loc,omitempty"`
	PS   *int `json:"ps,omitempty"`
	WiFi *int `json:"wifi,omitempty"`
}

type Beacon struct {
	Header
	Desc  string    `json:"desc,omitempty"`
	UUID  string    `json:"uuid"`
	Major int       `json:"major"`
	Minor int       `json:"minor"`
	Tst   int64     `json:"tst"`
	Acc   int       `json:"acc"`
	RSSI  int       `json:"rssi"`
	Prox  Proximity `json:"prox"`
}

type Cmd struct {
	Header
	Action Action `json:"action"`

	From          *int64         `json:"from,omitempty"`
	To            *int64         `json:"to,omitempty"`
	Waypoints     *Waypoints     `json:"waypoints,omitempty"`
	Configuration *Configuration `json:"configuration,omitempty"`

	Request RequestKind `json:"request,omitempty"`
	Status  int         `json:"status,omitempty"`
	Tour    *Tour       `json:"tour,omitempty"`
	Tours   []Tour      `json:"tours,omitempty"`
	NTours  *int        `json:"ntours,omitempty"`
}

type Steps struct {
	Header
	Tst   int64 `json:"tst"`
	Steps int   `json:"steps"`
	From  int64 `json:"from"`
	To    int64 `json:"to"`
}

type Card struct {
	Header
	TID  string `json:"tid"`
	Name string `json:"name,omitempty"`
	Face string `json:"face,omitempty"`
}

type Encrypted struct {
	Header
	Data string `json:"data"`
}

func (e *Encrypted) Decrypt(secret string) ([]byte, error) {
	if len(secret) > 32 {
		return nil, fmt.Errorf("excessive OwnTracks encryption key length: %d", len(secret))
	}
	raw, err := base64.StdEncoding.DecodeString(e.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode encrypted OwnTrack message (cause: %w)", err)
	}
	if len(raw) < 24+secretbox.Overhead {
		return nil, fmt.Errorf("insufficient encrypted OwnTracks message length length: %d", len(raw))
	}
	var key [32]byte
	var nonce [24]byte
	copy(key[:], secret)
	copy(nonce[:], raw[:24])
	plain, ok := secretbox.Open(nil, raw[24:], &nonce, &key)
	if !ok {
		return nil, fmt.Errorf("failed to decrypt encrypted OwnTracks message")
	}
	return plain, nil
}

type Request struct {
	Header
	Request RequestKind `json:"request"`
	Tour    *Tour       `json:"tour,omitempty"`
	UUID    string      `json:"uuid,omitempty"`
}

type Tour struct {
	Label string `json:"label"`
	From  string `json:"from"`
	To    string `json:"to"`
	UUID  string `json:"uuid,omitempty"`
	URL   string `json:"url,omitempty"`
}

type Unknown struct {
	Header
	Raw json.RawMessage `json:"-"`
}

func Decode(data []byte) (Message, error) {
	var header Header
	err := json.Unmarshal(data, &header)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal OwnTracks header (cause:  %w)", err)
	}
	var message Message
	switch header.Type {
	case TypeBeacon:
		message = &Beacon{}
	case TypeCard:
		message = &Card{}
	case TypeCmd:
		message = &Cmd{}
	case TypeConfiguration:
		message = &Configuration{}
	case TypeEncrypted:
		message = &Encrypted{}
	case TypeLocation:
		message = &Location{}
	case TypeLWT:
		message = &LWT{}
	case TypeRequest:
		message = &Request{}
	case TypeStatus:
		message = &Status{}
	case TypeSteps:
		message = &Steps{}
	case TypeTransition:
		message = &Transition{}
	case TypeWaypoint:
		message = &Waypoint{}
	case TypeWaypoints:
		message = &Waypoints{}
	case "":
		return nil, fmt.Errorf("invalid OwnTracks message; _type not set")
	default:
		return &Unknown{Header: header, Raw: append(json.RawMessage(nil), data...)}, nil
	}
	err = json.Unmarshal(data, message)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal OwnTracks message type %s (cause: %w)", header.Type, err)
	}
	return message, nil
}
