---
name: validation-and-input
description: Laravel for Go でリクエストボディ、クエリ文字列、フォーム、アップロード、カスタムルールをバリデーションする。入力用やクエリ用の構造体の定義、リクエストのバリデーション、PATCH 更新の処理、カスタムバリデーションルールの作成を行うときに使う。
---

# バリデーションと型付きリクエスト入力

ルールの全一覧、ネスト/リストのバリデーション、カスタムメッセージ、カスタムルールの API は、`<docs>/validation.md` と `<docs>/requests.md`(場所は `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` で調べる)を参照する。

## 基本ルールと落とし穴

- リクエスト入力は必ず `json` タグ付きの型付き構造体を通して読み取る。型なしの `r.Input`、`r.String`、`r.File` といったヘルパーは存在しない。
- ボディ入力とクエリ文字列は厳密に分離されている。`r.Validate[T]()` と `r.Bind[T]()` はリクエストボディだけを読み、`r.Query[T]()` と `r.QueryInto(&filters)` はクエリ文字列だけを読む。
- ルールはポインタレシーバ `func (f *StorePost) Rules() validation.Rules` に `validation.For(f, rule.Field(&f.Title, ...), ...)` を使って定義し、フィールド名の綴りを間違えるとコンパイルが通らないようにする。データベースのチェックには `model.Unique[models.Post]()` と `model.Exists[models.Post]()` を使う。
- `string` や `integer` のような型ルールは不要である。Go のフィールドの型が自動的にそれを強制する。
- `r.Validate[T]()` が返したエラーは、そのまま `web.Fail(err)` に渡す。Laravel は web と Inertia のフォームにはエラーとともに元のページへリダイレクトし、API クライアントには `422` の JSON レスポンスを返す。
- モデルの構造体に直接バリデーションしない(`r.Validate[models.Post]()`)。必ず専用の入力構造体にバリデーションし、許可したフィールドをモデルにコピーして、マスアサインメントを防ぐ。
- NULL 許容フィールドにはポインタ型のフィールド(`*string`)を使う(空のテキスト入力は、デフォルトのミドルウェアによってトリムされ `null` に変換される)。`PATCH` や部分更新のフォームで、フィールドの欠落が「現在の値を維持する」を、`null` が「クリアする」を意味する場合は `validation.Sometimes[T]` を使う。
- 金額や正確な小数値には `numeric.Decimal` を使う(`float64` は決して使わない)。
- HTTP リクエストの外(アクション、ジョブ、コマンドなど)で構造体をバリデーションするときは `validation.Validate(ctx, &input)` を使う。
- 一度しか使わないカスタムルールは `rule.Func(...)` でインラインに書くか、ハンドラのパッケージに置く。再利用するルールは `rules/` に置く。

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.Body, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", post.ID)
}
```
