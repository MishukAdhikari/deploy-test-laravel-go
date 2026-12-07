package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(t *schema.Blueprint) {
		t.ID()
		t.String("title")
		t.Boolean("completed").Default(false)
		t.Boolean("processed").Default(false)
	})
}
