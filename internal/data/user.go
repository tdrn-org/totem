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

package data

import (
	"bytes"
	"context"
	"fmt"
	"net"

	"github.com/tdrn-org/totem/internal/data/model"
	"github.com/tdrn-org/totem/internal/domain"
)

func (s *Store) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeUser, err := model.SelectUserByID(txCtx, tx, userID)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	user, err := s.model2User(storeUser)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Store) GetUserByTrackingLogin(ctx context.Context, login string) (*domain.User, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeUser, err := model.SelectUserByTrackingLogin(txCtx, tx, login)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	user, err := s.model2User(storeUser)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Store) ListUsers(ctx context.Context) ([]*domain.User, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeUsers, err := model.SelectUsers(txCtx, tx)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	users := make([]*domain.User, 0, len(storeUsers))
	for _, storeUser := range storeUsers {
		user, err := s.model2User(storeUser)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (s *Store) AddUser(ctx context.Context, name string, defaultLocation *domain.Location) (*domain.User, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeUser, err := model.InsertUser(txCtx, tx, name, defaultLocation.ID)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	user, err := s.model2User(storeUser)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Store) AddUserDevice(ctx context.Context, user *domain.User, mac net.HardwareAddr, name string) (*domain.UserDevice, error) {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	storeUser := model.ExistingUser(user.ID, user.Name, user.DefaultLocation.ID)
	device, err := storeUser.AddDevice(txCtx, tx, mac, name)
	if err != nil {
		return nil, err
	}

	err = tx.CommitTx(txCtx)
	if err != nil {
		return nil, err
	}

	return s.model2UserDevice(device)
}

func (s *Store) RemoveUserDevice(ctx context.Context, user *domain.User, mac net.HardwareAddr) error {
	n := 0
	for _, device := range user.Devices {
		if !bytes.Equal(device.MAC, mac) {
			user.Devices[n] = device
			n++
		}
	}
	user.Devices = user.Devices[:n]
	return s.UpdateUser(ctx, user)
}

func (s *Store) UpdateUser(ctx context.Context, user *domain.User) error {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	modelUser := s.user2Model(user)
	err = modelUser.Update(txCtx, tx)
	if err != nil {
		return err
	}

	return tx.CommitTx(txCtx)
}

func (s *Store) DeleteUser(ctx context.Context, user *domain.User) error {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	modelUser := s.user2Model(user)
	err = modelUser.Delete(txCtx, tx)
	if err != nil {
		return err
	}

	return tx.CommitTx(txCtx)
}

func (s *Store) model2User(storeUser *model.User) (*domain.User, error) {
	if storeUser == nil {
		return nil, nil
	}
	user := &domain.User{
		ID:              storeUser.ID,
		Name:            storeUser.Name,
		DefaultLocation: s.runtime.ResolveLocationID(storeUser.DefaultLocationID),
		Devices:         make([]*domain.UserDevice, 0, len(storeUser.Devices)),
	}
	for _, storeDevice := range storeUser.Devices {
		device, err := s.model2UserDevice(storeDevice)
		if err != nil {
			return nil, err
		}
		user.Devices = append(user.Devices, device)
	}
	user.Tracking = s.model2UserTracking(storeUser.Tracking)
	return user, nil
}

func (s *Store) model2UserDevice(storeDevice *model.UserDevice) (*domain.UserDevice, error) {
	deviceMAC, err := net.ParseMAC(storeDevice.MAC)
	if err != nil {
		return nil, fmt.Errorf("invalid MAC %q (cause: %w)", storeDevice.MAC, err)
	}
	device := &domain.UserDevice{
		MAC:  deviceMAC,
		Name: storeDevice.Name,
	}
	return device, nil
}

func (s *Store) model2UserTracking(storeTracking *model.UserTracking) *domain.UserTracking {
	if storeTracking == nil {
		return nil
	}
	tracking := &domain.UserTracking{
		Password: storeTracking.Password,
	}
	return tracking
}

func (s *Store) user2Model(user *domain.User) *model.User {
	storeUser := model.ExistingUser(user.ID, user.Name, user.DefaultLocation.ID)
	for _, device := range user.Devices {
		storeUser.ExistingDevice(device.MAC, device.Name)
	}
	if user.Tracking != nil {
		storeUser.ExistingTracking(user.Tracking.Login, user.Tracking.Password)
	}
	return storeUser
}
