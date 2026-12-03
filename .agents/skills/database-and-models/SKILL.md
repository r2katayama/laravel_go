---
name: database-and-models
description: Laravel for Go でモデル、リレーション、クエリ、マイグレーション、スキーマ変更、ファクトリを作る。models/ 配下のモデルの作成・変更、database/migrations/ 配下のマイグレーションの作成、データベースへのクエリ、ファクトリの定義を行うときに使う。
---

# データベース、モデル、マイグレーション

API の詳細は、インストール済みのフレームワークドキュメント(場所は `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` で調べる)を参照する: `models.md`、`model-relationships.md`、`migrations.md`、`schema.md`、`queries.md`、`pagination.md`、`factories.md`、`database.md`。

## モデルとリレーション

- モデルは `models/` に置く素の Go 構造体で、ベース型を埋め込まない。すべてのフィールドに `json` タグを付け、NULL 許容カラムにはポインタ型のフィールド(`*string`、`*time.Time`)を使い、データベース側にデフォルト値があるカラムには `db:",default"` を付ける。
- モデル、そのモデル固有の enum、認可アビリティは `models/<model>.go` にまとめ(プロジェクトがすでに別の `policies/` パッケージを使っている場合を除く)、上からモデル、ポリシー関数の順に並べる。モデルファクトリは `database/factories/` に置く。
- `model.Query[T]()`、`model.Create`、`model.Save`、`model.Delete`、`model.FromRoute[T]` には必ず `context.Context` を渡す(ハンドラでは `r`、ジョブやアクションでは `ctx`、テストでは `client.Context()`)。
- リレーションは `model` 構造体タグ(`model:"belongs_to"`、`model:"has_many"`、`model:"has_one"`、`model:"belongs_to_many"`)で宣言し、`json:"...,omitzero"` を付けて、ロードしていないリレーションが JSON に出力されないようにする。
- Laravel for Go では、リレーションが遅延ロードされることはない。必要なものを `.With("user", "comments")` で Eager Load するか、`model.Related` で明示的にクエリする。
- 件数を数えるためだけにリレーション全体をロードせず `WithCount` を使う。大きなデータセットは全件をメモリに載せずチャンクで処理する。ページネーションには決定的な `OrderBy` を組み合わせる(順序が重要なら `id` のような一意のタイブレーカーを加える)。
- 信頼できない入力を生の SQL に埋め込まない。パラメータはバインドし、ユーザーが選ぶソートカラムは許可リストで制限する。

```go
// models/post.go
package models

import "time"

type Post struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Body        *string    `json:"body"`
	Votes       int64      `json:"votes" db:",default"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}
```

## マイグレーションとスキーマ

- マイグレーションは `laravel make:migration create_posts_table`(または `go run . make:migration ...`)で生成する。このコマンドは `database/migrations/` にファイルを書き出し、`database/migrations/migrations.go` の `migrations.All` に登録する。マイグレーションを手書きした場合は自分で `migrations.All` に追加する。追加しないと実行されない。
- マイグレーションは前進のみで、`down` 関数もロールバックコマンドもない。共有環境や本番環境で実行済みのマイグレーションは編集もリネームもせず、新しい前進マイグレーションを書く。デプロイ前のローカル開発中であれば、未リリースのマイグレーションを編集して `laravel migrate:fresh` で作り直してよい。
- Laravel は各マイグレーションを `ctx` が運ぶトランザクションの中で実行するので、すべての `schema.*`、`db.*`、`model.*` 呼び出しに `ctx` を渡す。MySQL と MariaDB では DDL 文が暗黙的にコミットされるため、MySQL を対象にする場合はテーブル変更ごとにマイグレーションファイルを分ける。
- フレームワークが管理するテーブルは、スキーマを手書きせず、組み込みヘルパーを `migrations.All` で直接使う: `cache.CreateTables`、`feature.CreateTable`、`queue.CreateTables`、`session.CreateTable`、`workflow.CreateTables`。

```go
// database/migrations/2026_11_10_120000_create_posts_table.go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "published_at")
	})
}
```
