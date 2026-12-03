package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"app/domain"
)

func TestNormalizeTodoTitle(t *testing.T) {
	longest := strings.Repeat("あ", domain.TodoTitleMaxLength)

	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{name: "plain title", raw: "牛乳を買う", want: "牛乳を買う"},
		{name: "surrounding whitespace is removed", raw: "  牛乳を買う\t\n", want: "牛乳を買う"},
		{name: "surrounding full-width spaces are removed", raw: "　牛乳を買う　", want: "牛乳を買う"},
		{name: "inner whitespace is kept", raw: "牛乳 を買う", want: "牛乳 を買う"},
		{name: "one character", raw: "a", want: "a"},
		{name: "exactly the maximum length", raw: longest, want: longest},
		{name: "maximum length counts characters, not bytes", raw: " " + longest + " ", want: longest},
		{name: "one character over the maximum", raw: longest + "あ", wantErr: domain.ErrTodoTitleTooLong},
		{name: "empty", raw: "", wantErr: domain.ErrTodoTitleBlank},
		{name: "only whitespace", raw: " \t\n", wantErr: domain.ErrTodoTitleBlank},
		{name: "only full-width spaces", raw: "　　", wantErr: domain.ErrTodoTitleBlank},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NormalizeTodoTitle(tt.raw)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("title = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCompleteTodo(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	earlier := now.Add(-48 * time.Hour)

	t.Run("an open todo is completed at the current time", func(t *testing.T) {
		if got := domain.CompleteTodo(nil, now); !got.Equal(now) {
			t.Errorf("completed at %v, want %v", got, now)
		}
	})

	t.Run("a completed todo keeps its first completion time", func(t *testing.T) {
		if got := domain.CompleteTodo(&earlier, now); !got.Equal(earlier) {
			t.Errorf("completed at %v, want %v", got, earlier)
		}
	})
}
