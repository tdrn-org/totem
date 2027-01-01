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

package coords_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/totem/internal/coords"
)

func TestNormalizeBoundingBox(t *testing.T) {
	reference := coords.BoundingBox{
		LatMin: -17.0,
		LatMax: 3.0,
		LonMin: -34.0,
		LonMax: 6.0,
	}
	normalized := reference
	normalized.Normalize()
	require.Equal(t, reference, normalized)

	denormalized := reference
	denormalized.LonMax -= 360.0
	denormalized.LonMin -= 360.0
	normalized = denormalized
	normalized.Normalize()
	require.Equal(t, reference, normalized)

	denormalized = reference
	denormalized.LonMax += 360.0
	denormalized.LonMin += 360.0
	normalized = denormalized
	normalized.Normalize()
	require.Equal(t, reference, normalized)
}

func TestGetBoundingBox(t *testing.T) {
	// North pole
	bb1 := coords.GetBoundingBox(90.0, 180.0, 0.0)
	fmt.Println(bb1)
	bb1.Normalize()
	fmt.Println(bb1)
	bb2 := coords.GetBoundingBox(90.0, 180.0, 10.0)
	fmt.Println(bb2)
	bb2.Normalize()
	fmt.Println(bb2)

	// South pole
	bb3 := coords.GetBoundingBox(-90.0, 180.0, 0.0)
	fmt.Println(bb3)
	bb3.Normalize()
	fmt.Println(bb3)
	bb4 := coords.GetBoundingBox(-90.0, 180.0, 10.0)
	fmt.Println(bb4)
	bb4.Normalize()
	fmt.Println(bb4)

	// Somewhere
	bb5 := coords.GetBoundingBox(-17.0, 24.0, 0.0)
	fmt.Println(bb5)
	bb5.Normalize()
	fmt.Println(bb5)
	bb6 := coords.GetBoundingBox(-17.0, 24.0, 10.0)
	fmt.Println(bb6)
	bb6.Normalize()
	fmt.Println(bb6)
}

func TestDistanceKM(t *testing.T) {
	d1 := coords.DistanceKM(-17.0, 24.0, -1.0, 3.0)
	d2 := coords.DistanceKM(-1.0, 3.0, -17.0, 24.0)
	require.Less(t, math.Abs(d1-2906.1466446878003), 0.00001)
	require.Equal(t, d1, d2)
}
