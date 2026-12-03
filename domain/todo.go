// Package domain はアプリケーションの業務ルールを純粋な関数として持つ。
// フレームワークにもアプリケーションの他のパッケージにも依存せず、
// 現在時刻などルールに必要なものは呼び出し側が引数で渡す。
package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// TodoTitleMaxLength は ToDo のタイトルの最大長(文字数)。
const TodoTitleMaxLength = 100

var (
	ErrTodoTitleBlank   = errors.New("todo title is blank")
	ErrTodoTitleTooLong = errors.New("todo title is too long")
)

// NormalizeTodoTitle は raw の前後の空白を除き、ToDo のタイトルとして返す。
// 空白しか残らない場合は ErrTodoTitleBlank を、TodoTitleMaxLength 文字を
// 超える場合は ErrTodoTitleTooLong を返す。
func NormalizeTodoTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)

	if title == "" {
		return "", ErrTodoTitleBlank
	}
	if utf8.RuneCountInString(title) > TodoTitleMaxLength {
		return "", ErrTodoTitleTooLong
	}

	return title, nil
}

// CompleteTodo は now の時点で完了にした ToDo の完了日時を返す。
// completedAt は ToDo の現在の完了日時で、未完了なら nil を渡す。
// すでに完了している ToDo は、最初に完了した日時を保つ。
func CompleteTodo(completedAt *time.Time, now time.Time) time.Time {
	if completedAt != nil {
		return *completedAt
	}

	return now
}
