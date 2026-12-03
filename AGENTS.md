# Laravel for Go アプリケーション

これは Inertia + React + TypeScript + Tailwind のフロントエンドを備えた、フルスタックの Laravel for Go アプリケーションである。

## プロジェクト構成

- `bootstrap/app.go` — アプリケーションのオプション(`bootstrap.Options()`)。ルート、ミドルウェア、データベースドライバ、マイグレーション、シーダー、コマンド、スケジュール、リスナー、ジョブ、サービスを束ねる。
- `routes/` — ルート定義(`web.go`、`api.go`、`channels.go`)。
- `handlers/` — リソースごとに分けたリクエストハンドラのパッケージ。
- `models/` — データベースモデル(と `CurrentUser`)。
- `services/` — アプリケーションサービス。`services.New` で組み立て、`services.From(ctx)` で取得する。
- `domain/` — 業務ルール(計算・判定・不変条件)を純粋な関数として置く。フレームワークにもアプリケーションの他のパッケージにも依存せず、副作用を持たない。必要なデータと現在時刻は呼び出し側が渡す。ハンドラやアクションがここを呼び、永続化は `models/` を直接使う(Repository は作らない)。単体テストは同じ場所に置く(`domain/*_test.go`)。
- `commands/` — コンソールコマンドとスケジュールされたタスク。
- `jobs/` — キューに積むジョブ。
- `events/` と `listeners/` — アプリケーションのイベントとリスナー。
- `database/` — マイグレーション、シーダー、ファクトリ。
- `resources/js/pages/` — Inertia の React ページコンポーネント。
- `tests/feature/` — `tests.New(t)` を使う機能テストと、コンポーネントを直接呼ぶテスト。

## コマンド

- テストの実行: `go test ./...`(名前で絞る場合は `go test ./tests/feature -run Posts` など)
- アプリケーションコマンドの実行: `laravel <command>`(例: `laravel route:list`、`laravel list`、`laravel migrate`)。`laravel` CLI がない環境では `go run . <command>`
- Go の静的検査: `go vet ./...`
- Go の整形: `gofmt -w .`
- フロントエンドの型チェック: `npm run types:check`
- フロントエンドの lint と整形: `npm run check` / `npm run check:fix`
- フロントエンドのビルド: `npm run build`(SSR の場合は `npm run build:ssr`)

## 規約

- まずインストール済みのフレームワークのドキュメントを確認する。Laravel for Go の API を、PHP 版の Laravel や他の Go フレームワークから推測しない。`writing-laravel-go-apps` スキルを使い、インストールされている `go.laravel.com` のバージョンに対応するマークダウンのドキュメントを探して読む。
- 新しいコードを足す前に隣のファイルを確認し、アプリケーションの既存のパターンに合わせる。新しいフォルダはむやみに作らない。ドメインごとに整理し、モデルの認可ポリシーはモデルと同じ場所に置く(プロジェクトが `policies/` を使っているならそこに置く)。少数のイベントやリスナーは、型ごとにファイルを分けずにまとめる。
- ハンドラは薄く保ち、リソース単位で標準の CRUD アクション(`Index`、`Show`、`Create`、`Store`、`Edit`、`Update`、`Destroy`)を使う。これらの動詞に収まらない操作は、既存のリソースに独自の動詞の関数を足さず、目的を絞ったサブリソースのハンドラパッケージを作る。
- 表現力があり、率直で、Go らしいコードを書く。間接層を重ねるより、明確なドメインの名前、短くまとまった関数、浅い構造を優先する(先回りした Repository や抽象的なラッパは作らない)。コメントは控えめにし、自明でない「なぜ」だけを書く。コードが何をしているかは説明しない。
- テストは単純に保ち、アプリケーションの振る舞いに集中する。HTTP の機能テスト(`client.Get`、`client.Post` など)をサブシステムのフェイク(`queuetest.New`、`mailtest.New` など)と組み合わせて書き、ジョブ、リスナー、スケジュールされたロジックはそれぞれのテストファイルで直接テストする。変更は使い捨てのスクリプトではなく実際のテストで検証し、フレームワーク自体の振る舞いはテストしない。

## スキル

次の領域を扱うときは、`.agents/skills/` 配下の該当するスキルを読み込む。

- `writing-laravel-go-apps` — バージョンに対応したフレームワークドキュメントの探し方、アプリケーションの構造、リソースハンドラ、アクション関数、Go のスタイル。
- `database-and-models` — モデル、クエリ、リレーション、前進のみのマイグレーション、スキーマビルダー、ファクトリ。
- `validation-and-input` — 型付きのリクエストボディ(`r.Validate`)、クエリ構造体(`r.Query`)、`validation.For` のルール、カスタムルール。
- `auth-and-authorization` — セッションとリクエストの認証、`models.CurrentUser`、`auth.Ability` のポリシー、権限チェック。
- `queues-and-workflows` — キューに積むジョブ、永続的なワークフロー、イベント、リスナー、スケジュールされたタスク。
- `testing-laravel-go-apps` — 機能テストの書き方、データベース・ファクトリ・シーダーの準備、サブシステムのフェイク、ジョブやスケジュールされたコードの直接テスト。
- `inertia-frontend` — Inertia v3 + React + TypeScript のページ、フォーム、共有プロパティ、Vite Plus のアセット。

## Docker 環境

Go、Node.js、`laravel` CLI は `app` コンテナの中にだけ入っている(ホストのツールは使わない)。上のコマンドはすべて Docker Compose 経由で実行する。

- 起動と停止: `docker compose up -d` / `docker compose down`(`app` は `laravel dev` を実行し、サーバ、キューワーカー、Vite を起動する)
- コマンドの実行: `docker compose exec app <command>`(例: `docker compose exec app laravel migrate`、`docker compose exec app go test ./...`、`docker compose exec app npm run check`)
- ログ: `docker compose logs -f app`
- URL: アプリケーション `http://localhost:8104`、Vite 開発サーバ `http://localhost:5181`、MySQL 8.4 `localhost:33085`(データベース `laravel`、ユーザー `laravel`、パスワード `secret`。コンテナ内からのホスト名は `db`)
