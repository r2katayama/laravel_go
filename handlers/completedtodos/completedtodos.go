package completedtodos

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	todo.CompletedAt = new(domain.CompleteTodo(todo.CompletedAt, date.Now(r)))
	if err := model.Save(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todos.index")
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	todo.CompletedAt = nil
	if err := model.Save(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todos.index")
}
