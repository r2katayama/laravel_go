package todos

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
)

type NewTodo struct {
	Title string `json:"title"`
}

func (f *NewTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Message(rule.Required, "タイトルを入力してください。"), rule.Func(title)),
	)
}

func Index(r *web.Request) *web.Response {
	todos, err := model.Query[models.Todo]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "ToDo"})

	return inertia.Render("Todos/Index", inertia.Props{
		"todos":          todos,
		"titleMaxLength": domain.TodoTitleMaxLength,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTodo]()
	if err != nil {
		return web.Fail(err)
	}

	title, err := domain.NormalizeTodoTitle(form.Title)
	if err != nil {
		return web.Fail(err)
	}

	todo := models.Todo{Title: title}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todos.index")
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todos.index")
}

func title(_ context.Context, field validation.Field) error {
	_, err := domain.NormalizeTodoTitle(field.String())

	switch {
	case errors.Is(err, domain.ErrTodoTitleBlank):
		return field.Fail("タイトルを入力してください。")
	case errors.Is(err, domain.ErrTodoTitleTooLong):
		return field.Fail(fmt.Sprintf("タイトルは%d文字以内で入力してください。", domain.TodoTitleMaxLength))
	}

	return err
}
