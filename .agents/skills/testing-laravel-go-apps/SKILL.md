---
name: testing-laravel-go-apps
description: HTTP フィーチャーテスト、サブシステムのフェイク、ジョブ・リスナー・スケジュール処理の直接テストを使って、Laravel for Go アプリケーションの素直で有用性の高いテストを書く。tests/ 配下のテストを追加・更新するときに使う。
---

# Laravel for Go アプリケーションのテスト

正確なアサーションメソッドは、`<docs>/testing.md`(`.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` で場所を調べる)と、各サブシステムガイド(`queues.md`、`mail.md`、`events.md`、`notifications.md`、`http-client.md`、`filesystem.md`)の `# Testing` セクションを参照する。

## テストの基本方針

- テストするのは自分のアプリケーションであり、フレームワークではない。ルーティング、組み込みのバリデーションルール、ミドルウェアの配線、キューワーカー、`schedule:run` は動くものとみなし、`schedule:run` を手動で呼び出すテストや、フレームワーク内部を検証するテストを書かない。
- まず素直な HTTP フィーチャーテストを書く。`client.Get`、`client.Post`、`client.Put`、`client.Patch`、`client.Delete`、`client.PostJSON` で実際のリクエストを送り、副作用のあるサブシステムをフェイクにし、レスポンス、データベースの状態、ディスパッチされた処理をアサートする。
- ジョブ、リスナー、スケジュール処理は、それぞれ専用のテストファイルで直接テストする。スケジュールタスクは、スケジューラを経由せず、専用のテストファイルから元のジョブや関数を直接呼び出せるように構成する。
- 観測可能な振る舞いを、実際のテスト用データベース(クエリビルダは決してモックしない)とフレームワークのフェイクを使ってテストする。テスト用レコードは、ファクトリと名前付きステートを使ってその場で作る(例: `client.Create(factories.User.Unverified())`)。使い捨ての検証スクリプトより、実際のテストを優先する。

### エンドポイントのカバレッジチェックリスト

追加または変更したエンドポイントごとに、該当する境界をカバーする:

- 未認証のリクエスト(web ルートではログインへリダイレクト、API ルートでは `401`)。
- 権限のないリクエスト、またはテナントをまたぐリクエスト(`403`。レコードの存在を他のテナントに知られてはならない場合は `404`)。
- 不正な入力(期待するフィールドのバリデーションエラーをアサートする)。
- 正しい入力による正常系(レスポンス/リダイレクトと、永続化された DB の状態/ディスパッチされた副作用の両方をアサートする)。

## 1. フィーチャーテスト (HTTP)

フィーチャーテストは `tests/feature/`(`package feature_test`)に置き、リソースごとに整理する(例: `posts_test.go`、`published_posts_test.go`)。テストクライアントは `tests/tests.go` の `tests.New(t)` で作る。

各テストには独立したアプリケーションが与えられ、(`tests/tests.go` に `laraveltest.RefreshDatabase` があれば)自動的にロールバックされる独立したデータベースも与えられる。

```go
package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/tests"
)

func TestUsersCanCreateAPost(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)
	emails := mailtest.New(client)

	client.ActingAs(&user).
		Post("/posts", url.Values{
			"title": {"Hello World"},
			"body":  {"First post body."},
		}).
		AssertRedirect("/posts")

	client.AssertDatabaseHas("posts", db.Values{
		"user_id": user.ID,
		"title":   "Hello World",
	})

	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessPost]) bool {
		return job.Job.Title == "Hello World"
	})

	emails.AssertQueued(func(m mails.PostPublished, email mail.QueuedEmail) bool {
		return email.HasTo(user.Email)
	})
}
```

### リクエストヘルパー

- Web / Inertia のフォーム: `client.Post("/posts", url.Values{...})`(バリデーションに失敗すると、セッションエラーとともに元のページへリダイレクトされる)。
- JSON API: `client.GetJSON`、`client.PostJSON`、`client.PutJSON`、`client.PatchJSON`、`client.DeleteJSON`。
- 認証: セッション認証には `client.ActingAs(&user)`、ベアラートークンには `.WithToken("...")`。
- Inertia のアサーション: `.AssertInertia("Posts/Index").AssertProp("posts", ...)`(`docs/inertia.md#testing-pages` を参照)。
- データベースのアサーション: `client.AssertDatabaseHas`、`AssertDatabaseMissing`、`AssertDatabaseCount`、`AssertModelExists`、`AssertModelMissing`。または `client.Context()` を使ってモデルをクエリする。

## 2. データベース、ファクトリ、シーダー

- `tests/tests.go` の `laraveltest.RefreshDatabase` は常に有効にしておく。すべてのテストは、独立したデータベースのコピー上で、ロールバックされるトランザクションの中で実行される。そのため、テーブルを手動でクリーンアップするコードを書いたり、テストの中でテーブルを作ったりしない(スキーマの変更はマイグレーションで定義する)。
- アサーションに `1` のような自動採番 ID をハードコードしない。トランザクションをロールバックしてもデータベースのシーケンスはリセットされないので、必ず作成したモデルの実際の `ID` を参照する。
- テストごとのレコードは、ファクトリと名前付きステートを使ってその場で作り(例: `client.Create(factories.User)`、`client.CreateMany(3, factories.Post.For("user", user))`)、各テストが依存するデータをはっきり読み取れるようにする。新しいモデルを追加したら、必ず `database/factories/` にファクトリを追加する。
- `client.Seed("posts")` は、テストがより大きなフィクスチャのグラフを必要とするときだけ使う。ほぼすべてのテストが共通の基礎参照データを必要とするときは、`tests/tests.go` で `RefreshDatabase` と並べて `laraveltest.SeedOnce("roles")` を使う。

## 3. サブシステムのフェイク

リクエストを送る前に、各フェイクの `New` に `client` を渡す。アプリケーションが保持するフェイクは種類ごとに1つなので、最初の呼び出しで返されたハンドルを保持しておく。

| サブシステム | フェイク |
| --- | --- |
| キュー | `queued := queuetest.New(client)` |
| メール | `emails := mailtest.New(client)` |
| 通知 | `notifications := notificationtest.New(client)` |
| イベント | `dispatched := eventtest.New(client)` |
| HTTP クライアント | `http := httpclienttest.New(client)` |
| ブロードキャスト | `broadcasts := broadcasttest.New(client)` |
| プロセス | `processes := processtest.New(client)` |
| ファイルストレージ | `tests.New(t, laraveltest.FakeDisk("public"))` |
| フィーチャーフラグ | `feature.Fake(client.Context(), features.NewAPI, true)` |

Slack や SMS のような個々の配信チャネルを別々にフェイクにするより、通知全体をフェイクにする(`notificationtest.New(client)`)ことを優先する。アプリケーション独自のサービスは、リクエストを送る前に `services.From(client.Context())` のフィールドを差し替える。

## 4. ジョブ、リスナー、スケジュール処理の直接テスト

ジョブ、リスナー、スケジュールタスクのテストは、`tests/feature/` 配下の、対象を絞った専用のテストファイルに置く(例: `process_post_job_test.go`)。

### ジョブ

`client.Attempt(...)` でジョブの試行を1回だけ直接実行し、その結果と副作用をアサートする:

```go
func TestProcessingAPostMarksItReady(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)
	emails := mailtest.New(client)

	client.Attempt(jobs.ProcessPost{PostID: post.ID}).AssertSucceeded()

	updated, err := model.Find[models.Post](client.Context(), post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ProcessedAt == nil {
		t.Error("expected post to have processed_at set")
	}

	emails.AssertNothingSent()
}
```

ジョブの結果に使えるアサーション: `AssertSucceeded`、`AssertReleased`、`AssertReleasedAfter`、`AssertDeleted`、`AssertFailed`、`AssertFailedWith(target)`。リトライ回数に依存する振る舞いをテストするときは `queuetest.Number(n)` を渡す。

### スケジュールタスクとドメインアクション

テストで `schedule:run` を呼び出さない。代わりに、スケジュールからはジョブをディスパッチするか、素の関数/サービスを呼ぶようにしておき、そのジョブ(`client.Attempt(...)`)や関数を `client.Context()` で直接呼び出す(`context.Background()` や `t.Context()` はアプリケーションスコープを運ばないので決して使わない)。

### 時刻に依存する振る舞い

スリープせず、`client.Travel(25 * time.Hour)`、`client.TravelTo(...)`、`client.Freeze()`、`client.FreezeSecond()` を使う。

## テストの実行

```sh
go test ./...
go test ./tests/feature -run TestUsersCanCreateAPost
```
