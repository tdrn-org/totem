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

package data

import (
	"context"
	"fmt"
	"time"

	"github.com/tdrn-org/totem/internal/data/model"
)

func (s *Store) LogTracking(ctx context.Context, login, password string, lat, lon float64, poi string, timestamp time.Time) error {
	txCtx, tx, err := s.driver.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.RollbackUncommitedTx(txCtx)

	user, err := model.SelectUserByTrackingLogin(txCtx, tx, login)
	if err != nil {
		return err
	}
	if user == nil || user.Tracking == nil || user.Tracking.Password != password {
		return fmt.Errorf("failed to verify tracking access for user: %q", login)
	}
	_, err = model.LogTracking(txCtx, tx, user.ID, lat, lon, poi, timestamp)
	if err != nil {
		return err
	}

	return tx.CommitTx(txCtx)
}
