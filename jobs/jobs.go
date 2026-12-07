package jobs

import (
	"context"
	"go.laravel.com/db"
)

var All = []any{ProcessTodo{}}

type ProcessTodo struct {
	TodoID int64 `json:"todo_id"`
}

func (j ProcessTodo) Handle(ctx context.Context) error {
	_, err := db.Exec(ctx, "UPDATE todos SET processed = TRUE WHERE id = ?", j.TodoID)
	return err
}
