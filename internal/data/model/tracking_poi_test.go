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
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-database"
	"github.com/tdrn-org/totem/internal/data/model"
	"github.com/tdrn-org/totem/internal/domain/tracking"
)

func TestTrackingPOI(t *testing.T) {
	driver := newTestDB(t)
	defer driver.Close()

	runTestTx(t, driver, func(t *testing.T, ctx context.Context, tx *database.Tx) {
		// Add User
		user1, err := model.InsertUser(ctx, tx, "user1", "default")
		require.NoError(t, err)

		// Add POIs
		poi1, err := model.InsertTrackingPOI(ctx, tx, user1.ID, &tracking.UserPOI{Lat: -17.0, Lon: 123.0, RadiusKM: 1.0, Name: "poi1"})
		require.NoError(t, err)
		poi2, err := model.InsertTrackingPOI(ctx, tx, user1.ID, &tracking.UserPOI{Lat: 27.0, Lon: 58.0, RadiusKM: 5.0, Name: "poi2"})
		require.NoError(t, err)
		poi3, err := model.InsertTrackingPOI(ctx, tx, user1.ID, &tracking.UserPOI{Lat: 57.0, Lon: -23.0, RadiusKM: 10.0, Name: "poi3"})
		require.NoError(t, err)

		// Select POIs (3)
		pois, err := model.SelectTrackingPOIs(ctx, tx, user1.ID)
		require.NoError(t, err)
		require.Len(t, pois, 3)
		require.Equal(t, poi1, pois[0])
		require.Equal(t, poi2, pois[1])
		require.Equal(t, poi3, pois[2])

		// Select POIs (3)
		pois, err = model.SelectTrackingPOIsByCoords(ctx, tx, user1.ID, 26.99, 58.02)
		require.NoError(t, err)
		require.Len(t, pois, 1)
		require.Equal(t, poi2, pois[0])

		// Delete POIs
		err = model.DeleteTrackingPOIs(ctx, tx, user1.ID)
		require.NoError(t, err)

		// Select logs (0)
		pois, err = model.SelectTrackingPOIs(ctx, tx, user1.ID)
		require.NoError(t, err)
		require.Empty(t, pois)
	})
}
