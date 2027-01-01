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

package totem

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/tdrn-org/totem/config"
	"github.com/tdrn-org/totem/internal/notification"
)

func Notify(ctx context.Context, cfg *config.Config, message string) error {
	logger := slog.With(slog.String("message", message))
	logger.Info("sending message...")
	err := notification.Send(ctx, &cfg.Notify, message)
	if err != nil {
		return fmt.Errorf("failed to send message %q (cause: %w)", message, err)
	}
	logger.Info("message successfully sent")
	return nil
}
