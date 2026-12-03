package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestATodoCanBeCompleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Post(fmt.Sprintf("/todos/%d/completion", todo.ID), nil).AssertRedirect("/todos")

	if completedAt(t, client, todo.ID) == nil {
		t.Error("expected the todo to be completed")
	}
}

func TestCompletingATodoAgainKeepsItsFirstCompletionTime(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	todo := client.Create(factories.Todo)

	client.Post(fmt.Sprintf("/todos/%d/completion", todo.ID), nil)
	first := completedAt(t, client, todo.ID)
	if first == nil {
		t.Fatal("expected the todo to be completed")
	}

	client.Travel(25 * time.Hour)
	client.Post(fmt.Sprintf("/todos/%d/completion", todo.ID), nil).AssertRedirect("/todos")

	if again := completedAt(t, client, todo.ID); again == nil || !again.Equal(*first) {
		t.Errorf("completed at %v, want %v", again, first)
	}
}

func TestACompletedTodoCanBeReopened(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo.State(factories.Completed))

	client.Delete(fmt.Sprintf("/todos/%d/completion", todo.ID)).AssertRedirect("/todos")

	if at := completedAt(t, client, todo.ID); at != nil {
		t.Errorf("completed at %v, want an open todo", at)
	}
}

func TestCompletingAMissingTodoIsNotFound(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)
	client.Delete(fmt.Sprintf("/todos/%d", todo.ID))

	client.Post(fmt.Sprintf("/todos/%d/completion", todo.ID), nil).AssertNotFound()
}

func completedAt(t *testing.T, client *laraveltest.Client, id int64) *time.Time {
	t.Helper()

	todo, err := model.Find[models.Todo](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return todo.CompletedAt
}
