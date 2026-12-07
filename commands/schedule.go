package commands

import (
	"context"
	"log/slog"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("heartbeat", func(ctx context.Context) error {
		slog.InfoContext(ctx, "xCloud scheduler heartbeat")
		return nil
	}).EveryMinute()
}
