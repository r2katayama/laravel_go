package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/domain"
	"app/tests"
)

func TestTheTodoListShowsTheNewestTodoFirst(t *testing.T) {
	client := tests.New(t)
	older := client.Create(factories.Todo)
	newer := client.Create(factories.Todo.State(factories.Completed))

	client.Get("/todos").
		AssertOK().
		AssertInertia("Todos/Index").
		AssertProp("todos.0.id", newer.ID).
		AssertProp("todos.1.id", older.ID).
		AssertProp("todos.1.completed_at", nil).
		AssertProp("titleMaxLength", domain.TodoTitleMaxLength)
}

func TestATodoCanBeAdded(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"牛乳を買う"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"title": "牛乳を買う", "completed_at": nil})
}

func TestATodoNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"　 "}}).AssertInvalid("title")

	client.AssertDatabaseCount("todos", 0)
}

func TestATodoTitleCannotExceedTheMaximumLength(t *testing.T) {
	client := tests.New(t)
	longest := strings.Repeat("あ", domain.TodoTitleMaxLength)

	client.Post("/todos", url.Values{"title": {longest + "あ"}}).AssertInvalid("title")
	client.AssertDatabaseCount("todos", 0)

	client.Post("/todos", url.Values{"title": {longest}}).AssertValid()
	client.AssertDatabaseHas("todos", db.Values{"title": longest})
}

func TestATodoCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Delete(fmt.Sprintf("/todos/%d", todo.ID)).AssertRedirect("/todos")

	client.AssertModelMissing(&todo)
}

func TestDeletingAMissingTodoIsNotFound(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)
	client.Delete(fmt.Sprintf("/todos/%d", todo.ID))

	client.Delete(fmt.Sprintf("/todos/%d", todo.ID)).AssertNotFound()
}
