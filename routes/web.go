package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/todos"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", todos.Index)
	route.Post("/todos", todos.Store)
	route.Patch("/todos/{todo}", todos.Update)
	route.Delete("/todos/{todo}", todos.Destroy)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
