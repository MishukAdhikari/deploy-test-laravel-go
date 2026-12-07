package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
	"go.laravel.com/db"
)

func TestTodoLifecycle(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertOK().AssertInertia("Todos")
	client.Post("/todos", url.Values{"title": {"Check deployment"}}).AssertRedirect("/")
	client.AssertDatabaseHas("todos", db.Values{"title": "Check deployment", "processed": true, "completed": false})
	client.Patch("/todos/1", nil).AssertRedirect("/")
	client.AssertDatabaseHas("todos", db.Values{"id": 1, "processed": true, "completed": true})
	client.Delete("/todos/1").AssertRedirect("/")
	client.AssertDatabaseEmpty("todos")
}
