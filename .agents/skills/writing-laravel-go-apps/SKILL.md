---
name: writing-laravel-go-apps
description: インストール済みフレームワークの Markdown ドキュメント、リソース指向のハンドラ、Laravel for Go らしいパターンを使って、Laravel for Go のアプリケーションコードを構築・リファクタリングする。機能、ルート、ハンドラ、モデル、マイグレーション、バリデーション、ジョブ、メール、イベント、スケジューリングなど、バックエンドのアプリケーションコードを追加するときに使う。
---

# Laravel for Go アプリケーションの書き方

## 1. インストール済みフレームワークのドキュメントを参照する

`go.laravel.com` モジュールには、このアプリケーションが依存しているバージョンそのものの Markdown ドキュメント一式が同梱されている。フレームワークの API を使う前や変更する前に、必ず該当するガイドを確認する。Laravel PHP や他の Go フレームワークから推測しない。

このプロジェクトのドキュメントディレクトリの場所を調べる:

```sh
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

目次全体は `<docs>/documentation.md` から確認する。必要なガイドを直接開いてもよい:

| トピック | ガイド |
| --- | --- |
| アプリの構成、設定、サービス、コンテキスト | `structure.md`, `configuration.md`, `services.md`, `context.md` |
| ルーティング、ハンドラ、ミドルウェア、リクエスト、レスポンス | `routing.md`, `handlers.md`, `middleware.md`, `requests.md`, `responses.md`, `urls.md` |
| バリデーションとエラー | `validation.md`, `errors.md` |
| モデル、リレーション、ファクトリ、クエリ、マイグレーション | `models.md`, `model-relationships.md`, `factories.md`, `queries.md`, `migrations.md`, `pagination.md` |
| 認証、認可、メール確認、パスワード | `authentication.md`, `authorization.md`, `verification.md`, `passwords.md` |
| キュー、イベント、メール、通知、スケジューリング、ワークフロー | `queues.md`, `events.md`, `mail.md`, `notifications.md`, `scheduling.md`, `workflows.md` |
| キャッシュ、セッション、ストレージ、HTTP クライアント、レート制限 | `cache.md`, `session.md`, `filesystem.md`, `http-client.md`, `rate-limiting.md` |
| Inertia、ビュー、head メタデータ、Vite | `inertia.md`, `views.md`, `head.md`, `vite.md` |
| 時刻、文字列、コンソールコマンド | `time.md`, `strings.md`, `console.md` |
| テスト | `testing.md` |

## 2. コードの考え方とファイル構成

明快さと開発者の使いやすさを重んじる Laravel の姿勢に沿って、Go らしいコードを書く:

- コードを書く前に、隣接するファイル(近くのハンドラ、モデル、テスト)を確認し、アプリケーションで確立されたパターンに従う。同じことをする別のやり方を持ち込まない。
- 型にはドメインの名詞、操作には動詞、述語には `Is`、`Has`、`Can`、`Should` を使って名前を付ける(`Published`、`SendWelcomeEmail`、`IsExpired`)。汎用的な名前や省略した名前(`Process`、`HandleData`、`Mgr`)は使わない。パッケージやレシーバから文脈がすでに伝わる場合は、関数名を短く保つ。
- 高レベルの操作を先に置き、そこから呼ばれる非公開のヘルパーをその後に続ける。ファイルをアルファベット順ではなく上から下へ読めるようにするためである。コードはそれを所有するドメインに置き、何でも入れる `helpers`、`common`、`utils` パッケージは作らない。
- ヘルパー関数やメソッドを切り出すのは、その名前が呼び出し側を分かりやすくする場合、意味のあるポリシーや判断を分離する場合、実際の重複をなくす場合、明確な境界を示す場合である。行数制限を満たすために機械的に切り出さない。順序のある手順は、分割すると順序関係が見えなくなったり、中間状態の束を受け渡すことになったりするなら、まとめたままにする。呼び出し側がより明快な説明になるのか、単に短くなるだけなのかを自問する。
- 憶測に基づく抽象化よりも、モデルへの直接のクエリ、具象型、見通しのよい制御フローを優先する。早期リターンのガードと明示的なエラーチェックで主経路を平坦に保つ。密な式よりも読みやすいなら、明示的な `if`/`switch` の分岐を残す。リポジトリインタフェースやマネージャのラッパは、差し迫った現実の必要がない限り作らない。
- 論理的な段階(準備、ガード、主処理、最後の return)を区切るために、段落のように1行の空行を使う。密接に関連する行はまとめておき、ブロックのすぐ内側には空行を入れない。
- コメントは控えめに使う。ほとんど書かない。明快な名前と小さな関数にコードを説明させ、ブロックが何をしているかを語るコメントは決して書かない。自明でない *why*(外部 API の癖や微妙な不変条件など)のために、まれに `//` の実装コメントが本当に必要な場合は、`...` で終わる簡潔な1行にする。
- 新しいフォルダやファイルの作成には規律を持つ。ファイルやパッケージを分割するのは、別々の責務を抱えているときであり、行数を超えたときではない。Go では1ファイルに1つの型という制約がないことも覚えておく:
  - モデルの認可アビリティとモデル固有の enum は、モデルのファイル(例: `models/post.go`)にそのまま置く。ただし、プロジェクトがすでに別の `policies/` パッケージを使っている場合は除く。ファクトリは `database/factories/` に置く。
  - 関連するイベントはドメインごとに1つのファイルにまとめる。アプリにイベントやリスナーが数個しかないなら、1つの `events` ファイルや `listeners` ファイルにまとめておいてまったく問題ない。ドメイン別のファイルに分割するのは、ファイルが実際に大きくなったときだけにする。
  - スケルトンのディレクトリ構造を守り、ドメインごとに整理する。頼まれていないドキュメントファイルは作らない。

### 何をどこに置くか

| 対象 | 場所 |
| --- | --- |
| ルートとレートリミッタ | `routes/`(`web.go`、`api.go`、`channels.go`)。グローバルなレートリミッタは `bootstrap/app.go` |
| リソースハンドラ | `handlers/`(リソースごとに1パッケージ) |
| 再利用可能な HTTP ミドルウェア | `middleware/`(同じファイルで `go.laravel.com/middleware` も import する場合は、import にエイリアスを付ける) |
| カスタムバリデーションルール | 1回しか使わないなら `rule.Func` でインラインに書くか、ハンドラパッケージに置く。再利用するなら `rules/` |
| モデル、ポリシー、ファクトリ | `models/`(モデル固有の enum とポリシーはモデルのファイルに置く。`policies/` を使っている場合はそちら)。ファクトリは `database/factories/` |
| 再利用可能なドメインアクション | `actions/`(関連するアクションをドメインごとのファイルにまとめる。例: `actions/posts.go`、`actions/billing.go`) |
| キュージョブとジョブミドルウェア | `jobs/` |
| ワークフロー | `workflows/` |
| Mailable | `mails/` |
| 通知 | `notifications/` |
| イベントとリスナー | `events/` と `listeners/` |
| フィーチャーフラグ | `features/` |
| コンソールコマンドとスケジュール | `commands/`(スケジュールは `commands/schedule.go`) |
| アプリケーションサービスの配線 | `services/services.go` |
| 共有の値オブジェクト、enum、カスタムエラー、カスタムドライバ | `support/`(必要に応じてドメインごとに整理する。例: `support/billing/`) |

## 3. リソース指向の薄いハンドラ

`handlers/` はリソースごとのパッケージで構成し、各パッケージを標準的な CRUD アクションに絞る(ルートを個別に登録する場合も、グループで登録する場合も同じ):

- `Index` — リソースの一覧を表示する
- `Create` — 作成フォームを表示する
- `Store` — バリデーションしてリソースを作成する
- `Show` — 単一のリソースを表示する
- `Edit` — 編集フォームを表示する
- `Update` — バリデーションしてリソースを更新する
- `Destroy` — リソースを削除する

### 独自の動詞ではなくサブリソースを切り出す

操作がこの7つのアクションに収まらないときは、既存のハンドラパッケージに `Publish`、`Archive`、`Resend` のような独自の動詞を足さず、`handlers/` の下に新しいリソースパッケージを作る。Go のパッケージ命名規則に従い、名前はすべて小文字にして、アンダースコアや大文字小文字の混在を使わない。アプリ全体で曖昧にならないなら、より短いドメイン名詞を選ぶ(たとえば、エクスポートが1種類しかないなら `handlers/exports`):

- 投稿の公開 → `handlers/publishedposts/publishedposts.go`(`Store`、`Destroy`)
- プロジェクトのアーカイブ → `handlers/projectarchives/projectarchives.go`(`Store`、`Destroy`)
- 招待の再送 → `handlers/invitationresends/invitationresends.go`(`Store`)
- 請求書のエクスポート → `handlers/invoiceexports/invoiceexports.go`(`Store`、`Show`)

これらのパッケージを `handlers/` の直下にフラットに置くことで、`routes/web.go` での import の衝突やエイリアスを避けられ、どのハンドラパッケージも小さく、予測しやすく、たどりやすいまま保てる。

### ハンドラを薄く保つ

ハンドラは、HTTP のやり取りの短い要約のように読めるべきである:

1. リクエストから型付きの入力を読む: ボディの入力は `r.Validate[NewPost]()` または `r.Bind[NewPost]()`(ボディのみ。クエリパラメータは読まない)、クエリパラメータは `r.Query[PostFilters]()` または `r.QueryInto(&filters)`(クエリ文字列のみ。型なしの `r.Input`/`r.String`/`r.File` ヘルパーは存在しない)、ルートモデルは `model.FromRoute[models.Post](r, "post")`、サインイン中のユーザーは `models.CurrentUser(r)` で取得する。
2. ポリシーで認可する(`auth.Authorize(r, ...)`)。
3. アクションを実行する。モデル操作、`services.From(r)` 経由の的を絞ったドメイン関数/サービス、またはジョブ/イベント/メールのディスパッチである。
4. レスポンスを返す。`inertia.Render(...)`、`web.Redirect(...)`、`web.JSON(...)` のいずれかを使い、失敗時は `web.Fail(err)` または `web.Abort(status)` を使う。

再利用可能な複数ステップのドメイン操作は `actions/` のプレーンな関数に移す(ドメインごとのファイルにまとめる。例: `actions/posts.go`、`actions/billing.go`)。外部 API の呼び出しや遅い副作用は、ハンドラ本体を膨らませずにジョブ(`jobs/`)やサービス(`services/`)に移す。

```go
package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewPost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *NewPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}
```

### アクション関数

複数ステップのドメイン操作が、ハンドラ、ジョブ、コマンドをまたいで再利用される場合、またはハンドラを読みにくくする場合は、`package actions` にプレーンな関数として切り出し、関連する操作をドメインごとのファイル(`actions/posts.go`、`actions/billing.go`)にまとめる。1つのフラットな `actions` パッケージに置いておくことで、`handlers/<resource>` や `posts` のようなローカル変数とのパッケージ名の衝突を避けられる。第1引数に `context.Context` を取り、空の構造体で包まずに直接の関数として書く:

```go
// actions/posts.go
package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func PublishPost(ctx context.Context, post *models.Post) error {
	now := date.Now(ctx)
	post.PublishedAt = &now

	if err := model.Save(ctx, post); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.PostPublished{PostID: post.ID})
}
```

あとは、ハンドラ、ジョブ、コマンドからすっきりと呼び出す:

```go
func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", &post)
}
```

## 4. スケジュールされた処理とバックグラウンドジョブの整理

スケジュールされたタスクのコールバックは薄く保つ。`commands/` のスケジューラからは、ジョブ、またはプレーンな関数/サービスのメソッドを指すようにし、スケジューラを経由せずに中身のロジックを直接呼び出してテストできるようにする。

## 5. クエリ、セキュリティ、フレームワークの流儀

- 一覧を表示するときはリレーションを Eager Load する。数えるためだけにリレーション全体を読み込まず、リレーションのカウント(`WithCount`)を使う。大きなデータセットはチャンクに分けて処理する。ページネーションには必ず決定的な `OrderBy` を組み合わせる(必要なら `id` のような一意のタイブレーカーも含める)。
- 認証は認可ではなく、バリデーションも認可ではない。保護されたアクションは、ポリシーで明示的に認可する(テナント間の分離のために、レコードが存在するかどうかを明かすべきでない場合は、`403` より `404` を選ぶ)。信頼できない入力を生の SQL に埋め込まない(必ずパラメータをバインドし、ユーザーが選ぶソート列は許可リストで制限する)。環境変数は、ハンドラのあちこちで読まずに、`services.New` / config で読む。
- I/O を行う関数やアプリケーションスコープを読む関数には、第1引数として `context.Context` を渡す。ハンドラからモデル、クエリ、サービスへは、`*web.Request` としてではなく `r`(`context.Context` を実装している)を渡す。
- ハンドラは `*web.Response` を返し、失敗時は `web.Fail(err)` または `web.Abort(status)` を使う。ハンドラより下のコードは、`fmt.Errorf("...: %w", err)` でラップしたエラーを返す。
- 現在時刻は必ず `date.Now(ctx)` で読む(`time.Now()` は使わない)。テストが `client.Travel(...)` で時刻を制御できるようにするためである。
- デコードする構造体には `json` タグを付ける(`encoding/json/v2` はフィールド名の完全一致で照合する)。
- ルート、ミドルウェア、データベースドライバ、マイグレーション、シーダー、コマンド、スケジュール、リスナー、ジョブ、サービスは、`bootstrap/app.go` と `services/services.go` で明示的に配線する。
