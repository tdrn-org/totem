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
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/data/model"
)

func TestPresenceLog(t *testing.T) {
	driver := newTestDB(t)
	defer driver.Close()

	runTestTx(t, driver, func(t *testing.T, ctx context.Context, tx *database.Tx) {
		// Add User
		user1, err := model.InsertUser(ctx, tx, "user1", "default")
		require.NoError(t, err)

		// Add logs
		log1, err := model.LogPresence(ctx, tx, user1.ID, "default", true, netip.Addr{}, "")
		require.NoError(t, err)
		log2, err := model.LogPresence(ctx, tx, user1.ID, "default", false, netip.Addr{}, "")
		require.NoError(t, err)
		log3, err := model.LogPresence(ctx, tx, user1.ID, "default", true, netip.Addr{}, "")
		require.NoError(t, err)

		// Select logs (2)
		logs, err := model.SelectPresenceLogs(ctx, tx, log1.UserID)
		require.NoError(t, err)
		require.Len(t, logs, 2)
		require.Equal(t, log2, logs[1])
		require.Equal(t, log3, logs[0])

		// Delete logs
		err = model.DeletePresenceLogs(ctx, tx, log1.UserID)
		require.NoError(t, err)

		// Select logs (0)
		logs, err = model.SelectPresenceLogs(ctx, tx, log1.UserID)
		require.NoError(t, err)
		require.Empty(t, logs)
	})
}
