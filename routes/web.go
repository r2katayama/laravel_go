package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/completedtodos"
	"app/handlers/todos"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/todos", todos.Index).Name("todos.index")
	route.Post("/todos", todos.Store).Name("todos.store")
	route.Delete("/todos/{todo}", todos.Destroy).Name("todos.destroy")
	route.Post("/todos/{todo}/completion", completedtodos.Store).Name("todos.completion.store")
	route.Delete("/todos/{todo}/completion", completedtodos.Destroy).Name("todos.completion.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
