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

package domain

import (
	"crypto/subtle"
	"errors"
	"net"
)

var ErrInvalidUserOrLogin error = errors.New("invalid user or login")
var ErrTrackingDisabled error = errors.New("user tracking disabled")
var ErrInvalidTrackingPassword error = errors.New("invalid tracking password")

type User struct {
	ID              string
	Name            string
	DefaultLocation *Location
	Devices         []*UserDevice
	Tracking        *UserTracking
}

func (u *User) Equal(other *User) bool {
	return u.ID == other.ID
}

func (u *User) CheckTrackingPassword(password string) error {
	if u == nil {
		return ErrInvalidUserOrLogin
	}
	if u.Tracking == nil {
		return ErrTrackingDisabled
	}
	if subtle.ConstantTimeCompare([]byte(u.Tracking.Password), []byte(password)) != 1 {
		return ErrInvalidTrackingPassword
	}
	return nil
}

type UserDevice struct {
	MAC  net.HardwareAddr
	Name string
}

type UserTracking struct {
	Login    string
	Password string
}
