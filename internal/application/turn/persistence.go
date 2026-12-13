package turn

import (
	"context"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// Work is request-local. Abandoning a rejected or unnarrated turn discards
// these writes without opening a database transaction.
func (s *Service) stage(write func(context.Context) error) {
	s.writes = append(s.writes, write)
}

func (s *Service) stageMonster(campaign string, m *models.Monster) {
	id, hp := m.MonsterID, m.HitPoints
	s.stage(func(ctx context.Context) error { return s.monsters.UpdateHitPoints(ctx, campaign, id, hp) })
}
