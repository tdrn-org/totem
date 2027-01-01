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

package model

import (
	"context"
	_ "embed"
	"net"

	"github.com/tdrn-org/go-database"
)

type User struct {
	ID                string `db:"id"`
	Name              string `db:"name"`
	DefaultLocationID string `db:"default_location_id"`
	Devices           []*UserDevice
	Tracking          *UserTracking
}

type UserDevice struct {
	MAC    string `db:"mac"`
	Name   string `db:"name"`
	UserID string `db:"user_id"`
}

type UserTracking struct {
	UserID   string `db:"user_id"`
	Login    string `db:"login"`
	Password string `db:"password"`
}

//go:embed user.insert.sql
var insertUserSQL string

// InsertUser inserts a new user without any devices and tracking.
func InsertUser(ctx context.Context, tx *database.Tx, name, defaultLocationID string) (*User, error) {
	user := &User{
		ID:                database.NewID(),
		Name:              name,
		DefaultLocationID: defaultLocationID,
		Devices:           []*UserDevice{},
	}
	err := tx.ExecTx(ctx, insertUserSQL, user.ID, user.Name, user.DefaultLocationID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// ExistingUser creates a new user without any devices and tracking, from already stored data
func ExistingUser(id, name, defaultLocationID string) *User {
	return &User{
		ID:                id,
		Name:              name,
		DefaultLocationID: defaultLocationID,
		Devices:           []*UserDevice{},
	}
}

// ExistingDevice creates a new device for the given user, from already stored data
func (u *User) ExistingDevice(mac net.HardwareAddr, name string) *UserDevice {
	device := &UserDevice{
		MAC:    mac.String(),
		Name:   name,
		UserID: u.ID,
	}
	u.Devices = append(u.Devices, device)
	return device
}

// ExistingTracking creates a tracking for the given user, from already stored data
func (u *User) ExistingTracking(login, password string) *UserTracking {
	tracking := &UserTracking{
		UserID:   u.ID,
		Login:    login,
		Password: password,
	}
	u.Tracking = tracking
	return tracking
}

//go:embed user.update_by_id.sql
var updateUserByIDSQL string

// Update updates the stored data for the user as well as any associated device
func (u *User) Update(ctx context.Context, tx *database.Tx) error {
	err := tx.ExecTx(ctx, updateUserByIDSQL, u.Name, u.DefaultLocationID, u.ID)
	if err != nil {
		return err
	}
	err = u.updateUserDevices(ctx, tx)
	if err != nil {
		return err
	}
	return u.updateUserTracking(ctx, tx)
}

//go:embed user_device.update_by_mac.sql
var updateUserDeviceByMACSQL string

func (u *User) updateUserDevices(ctx context.Context, tx *database.Tx) error {
	for _, device := range u.Devices {
		err := tx.ExecTx(ctx, updateUserDeviceByMACSQL, device.Name, device.MAC, device.UserID)
		if err != nil {
			return err
		}
	}
	return nil
}

//go:embed user_tracking.update.sql
var updateUserTrackingByUserIDSQL string

func (u *User) updateUserTracking(ctx context.Context, tx *database.Tx) error {
	if u.Tracking == nil {
		return nil
	}
	return tx.ExecTx(ctx, updateUserTrackingByUserIDSQL, u.Tracking.Login, u.Tracking.Password, u.Tracking.UserID)
}

//go:embed user_device.insert.sql
var insertUserDeviceSQL string

// AddDevice creates and stores a new device for the given user.
func (u *User) AddDevice(ctx context.Context, tx *database.Tx, mac net.HardwareAddr, name string) (*UserDevice, error) {
	device := &UserDevice{
		MAC:    mac.String(),
		Name:   name,
		UserID: u.ID,
	}
	err := tx.ExecTx(ctx, insertUserDeviceSQL, device.MAC, device.Name, device.UserID)
	if err != nil {
		return nil, err
	}
	u.Devices = append(u.Devices, device)
	return device, nil
}

//go:embed user_device.delete_by_mac.sql
var deleteUserDeviceByMACSQL string

// RemoveDevice removes and deletes the given device for the given user.
func (u *User) RemoveDevice(ctx context.Context, tx *database.Tx, mac net.HardwareAddr) error {
	macString := mac.String()
	err := tx.ExecTx(ctx, deleteUserDeviceByMACSQL, macString, u.ID)
	if err != nil {
		return err
	}
	n := 0
	for _, device := range u.Devices {
		if device.MAC != macString {
			u.Devices[n] = device
			n++
		}
	}
	u.Devices = u.Devices[:n]
	return nil
}

//go:embed user_tracking.insert.sql
var insertUserTrackingSQL string

// AddTracking creates and stores a tracking for the given user.
func (u *User) AddTracking(ctx context.Context, tx *database.Tx, login, password string) (*UserTracking, error) {
	tracking := &UserTracking{
		UserID:   u.ID,
		Login:    login,
		Password: password,
	}
	err := tx.ExecTx(ctx, insertUserTrackingSQL, tracking.UserID, tracking.Login, tracking.Password)
	if err != nil {
		return nil, err
	}
	u.Tracking = tracking
	return tracking, nil
}

//go:embed user_tracking.delete.sql
var deleteUserTrackingSQL string

// RemoveDevice removes and deletes the given device for the given user.
func (u *User) RemoveTracking(ctx context.Context, tx *database.Tx) error {
	return tx.ExecTx(ctx, deleteUserTrackingSQL, u.ID)
}

//go:embed user.select_by_id.sql
var selectUserByIDSQL string

// SelectUserByID loads an user by it's ID.
func SelectUserByID(ctx context.Context, tx *database.Tx, userID string) (*User, error) {
	userRow, err := tx.QueryRowTx(ctx, selectUserByIDSQL, userID)
	if err != nil {
		return nil, err
	}
	user := &User{
		ID: userID,
	}
	err = database.ScanRow(userRow, user, "name", "default_location_id")
	if database.NoRows(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	userDevices, err := user.selectUserDevices(ctx, tx)
	if err != nil {
		return nil, err
	}
	userTracking, err := user.selectUserTracking(ctx, tx)
	if err != nil {
		return nil, err
	}
	user.Devices = userDevices
	user.Tracking = userTracking
	return user, nil
}

//go:embed user.select_by_tracking_login.sql
var selectUserByTrackingLoginSQL string

// SelectUserByName loads an user by it's name.
func SelectUserByTrackingLogin(ctx context.Context, tx *database.Tx, login string) (*User, error) {
	userRow, err := tx.QueryRowTx(ctx, selectUserByTrackingLoginSQL, login)
	if err != nil {
		return nil, err
	}
	user := &User{}
	err = database.ScanRow(userRow, user, "id", "name", "default_location_id")
	if database.NoRows(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	userDevices, err := user.selectUserDevices(ctx, tx)
	if err != nil {
		return nil, err
	}
	userTracking, err := user.selectUserTracking(ctx, tx)
	if err != nil {
		return nil, err
	}
	user.Devices = userDevices
	user.Tracking = userTracking
	return user, nil
}

//go:embed user.select.sql
var selectUserSQL string

// SelectUsers load all stored users.
func SelectUsers(ctx context.Context, tx *database.Tx) ([]*User, error) {
	users := make([]*User, 0)
	userRows, err := tx.QueryTx(ctx, selectUserSQL)
	if err != nil {
		return nil, err
	}
	defer userRows.Close()
	for userRows.Next() {
		user := &User{}
		err = database.Scan(userRows, user)
		if err != nil {
			return nil, err
		}
		userDevices, err := user.selectUserDevices(ctx, tx)
		if err != nil {
			return nil, err
		}
		userTracking, err := user.selectUserTracking(ctx, tx)
		if err != nil {
			return nil, err
		}
		user.Devices = userDevices
		user.Tracking = userTracking
		users = append(users, user)
	}
	return users, nil
}

//go:embed user_device.select.sql
var selectUserDevicesSQL string

func (u *User) selectUserDevices(ctx context.Context, tx *database.Tx) ([]*UserDevice, error) {
	userDeviceRows, err := tx.QueryTx(ctx, selectUserDevicesSQL, u.ID)
	if err != nil {
		return nil, err
	}
	defer userDeviceRows.Close()
	userDevices := make([]*UserDevice, 0)
	for userDeviceRows.Next() {
		userDevice := &UserDevice{
			UserID: u.ID,
		}
		err = database.Scan(userDeviceRows, userDevice)
		if err != nil {
			return nil, err
		}
		userDevices = append(userDevices, userDevice)
	}
	return userDevices, nil
}

//go:embed user_tracking.select.sql
var selectUserTrackingSQL string

func (u *User) selectUserTracking(ctx context.Context, tx *database.Tx) (*UserTracking, error) {
	userTrackingRow, err := tx.QueryRowTx(ctx, selectUserTrackingSQL, u.ID)
	if err != nil {
		return nil, err
	}
	userTracking := &UserTracking{
		UserID: u.ID,
	}
	err = database.ScanRow(userTrackingRow, userTracking, "login", "password")
	if database.NoRows(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return userTracking, nil
}

//go:embed user.delete_by_id.sql
var deleteUserByIDSQL string

//go:embed user_device.delete.sql
var deleteUserDevicesSQL string

// Delete deletes the given user and any associated user device
func (u *User) Delete(ctx context.Context, tx *database.Tx) error {
	err := tx.ExecTx(ctx, deleteUserTrackingSQL, u.ID)
	if err != nil {
		return err
	}
	err = tx.ExecTx(ctx, deleteUserDevicesSQL, u.ID)
	if err != nil {
		return err
	}
	return tx.ExecTx(ctx, deleteUserByIDSQL, u.ID)
}
