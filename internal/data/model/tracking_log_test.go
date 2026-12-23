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

package model_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/data/model"
)

func TestTrackingLog(t *testing.T) {
	driver := newTestDB(t)
	defer driver.Close()

	runTestTx(t, driver, func(t *testing.T, ctx context.Context, tx *database.Tx) {
		// Add User
		user1, err := model.InsertUser(ctx, tx, "user1", "default")
		require.NoError(t, err)

		// Add logs
		now := time.Now()
		log1, err := model.LogTracking(ctx, tx, user1.ID, 1.0, 2.0, "poi1", now.Add(-25*time.Hour))
		require.NoError(t, err)
		log2, err := model.LogTracking(ctx, tx, user1.ID, 2.0, 3.0, "", now.Add(-1*time.Hour))
		require.NoError(t, err)
		log3, err := model.LogTracking(ctx, tx, user1.ID, 3.0, 2.0, "poi2", now)
		require.NoError(t, err)

		// Select logs (2)
		logs, err := model.SelectTrackingLogs(ctx, tx, log1.UserID)
		require.NoError(t, err)
		require.Len(t, logs, 2)
		require.Equal(t, log2, logs[1])
		require.Equal(t, log3, logs[0])

		// Delete logs
		err = model.DeleteTrackingLogs(ctx, tx, log1.UserID)
		require.NoError(t, err)

		// Select logs (0)
		logs, err = model.SelectTrackingLogs(ctx, tx, log1.UserID)
		require.NoError(t, err)
		require.Empty(t, logs)
	})
}
