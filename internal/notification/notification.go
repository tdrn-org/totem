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

package notification

import (
	"context"
	"log/slog"
	"time"

	"github.com/tdrn-org/go-notify/mattermost"
	"github.com/tdrn-org/totem/config"
	"github.com/tdrn-org/totem/internal/data"
	"github.com/tdrn-org/totem/internal/domain"
	"github.com/tdrn-org/totem/internal/domain/pulse"
	"github.com/tdrn-org/totem/internal/domain/tracking"
)

type Runtime interface {
	DataStore() *data.Store
}

type Service struct {
	runtime            Runtime
	cfg                *config.NotifyConfig
	mattermostPayloads *mattermost.PayloadFactory[mattermostParams]
	logger             *slog.Logger
}

func NewService(runtime Runtime, cfg *config.NotifyConfig) (*Service, error) {
	mattermostPayloads, err := newPayloadFactory(cfg)
	if err != nil {
		return nil, err
	}
	service := &Service{
		runtime:            runtime,
		cfg:                cfg,
		mattermostPayloads: mattermostPayloads,
		logger:             slog.Default(),
	}
	return service, nil
}

func (s *Service) NotifyPresenceTransition(ctx context.Context, user *domain.User, log *data.UserPresenceLog) {
	notification := s.cfg.DepartureNotification
	if log.Active {
		notification = s.cfg.ArrivalNotification
	}
	payload := s.mattermostPayloads.NewPayload(notification)
	for _, profile := range s.cfg.Profiles {
		if !profile.Presence {
			continue
		}
		params := &mattermostPresenceTransitionParams{
			Agent:    profile.Agent,
			User:     user.Name,
			Location: log.Location.Name,
		}
		err := payload.Send(ctx, params)
		if err != nil {
			s.logger.Warn("failed to send presence transition notification", slog.Any("err", err))
		}
	}
}

func (s *Service) NotifyTrackingTransition(ctx context.Context, user *domain.User, log *tracking.UserLog) {
	notification := s.cfg.EnterPOINotification
	if log.Event == tracking.EventLeave {
		notification = s.cfg.LeavePOINotification
	}
	payload := s.mattermostPayloads.NewPayload(notification)
	for _, profile := range s.cfg.Profiles {
		if !profile.Presence {
			continue
		}
		params := &mattermostTrackingTransitionParams{
			Agent: profile.Agent,
			User:  user.Name,
			POI:   log.POI,
		}
		err := payload.Send(ctx, params)
		if err != nil {
			s.logger.Warn("failed to send tracking transition notification", slog.Any("err", err))
		}
	}
}

func (s *Service) NotifySchedules(ctx context.Context, last, now time.Time) error {
	for _, schedule := range s.cfg.Schedules {
		if schedule.Schedule.InInterval(last, now) {
			params := &mattermostAgentParams{
				Agent:    schedule.Agent,
				Cooldown: time.Duration(schedule.Cooldown),
			}
			payload := s.mattermostPayloads.NewPayload(schedule.Notification)
			err := payload.Send(ctx, params)
			if err != nil {
				s.logger.Warn("failed to send scheduled notification", slog.Any("err", err))
			}
		}
	}
	return nil
}

func (s *Service) PostPulse(ctx context.Context, pulse *pulse.Pulse) {
	payload := s.mattermostPayloads.NewPayload(s.cfg.PulseNotification)
	params := &mattermostMessageParams{
		Agent:   pulse.Agent,
		Message: pulse.Message,
	}
	err := payload.Send(ctx, params)
	if err != nil {
		s.logger.Warn("failed to send transition notification", slog.Any("err", err))
	}
}
