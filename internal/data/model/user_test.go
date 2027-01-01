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

package model_test

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/data/model"
)

func TestUser(t *testing.T) {
	driver := newTestDB(t)
	defer driver.Close()

	runTestTx(t, driver, func(t *testing.T, ctx context.Context, tx *database.Tx) {
		// Insert user
		user1, err := model.InsertUser(ctx, tx, "user1", "default")
		require.NoError(t, err)

		// Add user device
		device1MAC, _ := net.ParseMAC("01:02:03:04:05:06")
		device1, err := user1.AddDevice(ctx, tx, device1MAC, "Device1")
		require.NoError(t, err)
		require.Equal(t, device1MAC.String(), device1.MAC)

		// Add user tracking
		tracking, err := user1.AddTracking(ctx, tx, "login", "password")
		require.NoError(t, err)
		require.Equal(t, tracking.Password, "password")

		// Select all users (1)
		users, err := model.SelectUsers(ctx, tx)
		require.NoError(t, err)
		require.Len(t, users, 1)
		user2 := users[0]
		require.Equal(t, user1, user2)

		// Select user (by ID)
		user2, err = model.SelectUserByID(ctx, tx, user1.ID)
		require.NoError(t, err)
		require.Equal(t, user1, user2)

		// Select user (by name)
		user2, err = model.SelectUserByTrackingLogin(ctx, tx, user1.Tracking.Login)
		require.NoError(t, err)
		require.Equal(t, user1, user2)

		// Delete user
		err = user2.Delete(ctx, tx)
		require.NoError(t, err)

		// Select all users (0)
		users, err = model.SelectUsers(ctx, tx)
		require.NoError(t, err)
		require.Len(t, users, 0)
	})
}
