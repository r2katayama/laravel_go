# laravel_go

[Laravel for Go](https://laravel.com/go/docs)(ベータ版)を Docker 上で動かし、シンプルな ToDo アプリを作って試すためのリポジトリです。

Laravel for Go は 1.0 より前のため、API や設定が互換性なく変わることがあります。

## できること

- ToDo の一覧表示(新しい順)
- ToDo の追加(タイトルは前後の空白を除いて 1〜100 文字)
- 完了にする、未完了に戻す
- 削除

ログイン機能はなく、ToDo は全員共通の 1 つのリストです。

## 技術構成

| 分類 | 内容 |
| --- | --- |
| バックエンド | Go 1.27 / Laravel for Go v0.1.0 |
| フロントエンド | Inertia v3 / React 19 / TypeScript / Tailwind CSS v4 / Vite Plus |
| データベース | MySQL 8.4 |
| 実行環境 | Docker Compose |

セッション、キャッシュ、キューはすべてデータベースに保存するため、Redis などは使いません。

## 必要なもの

- Docker と Docker Compose

Go、Node.js、`laravel` CLI は `app` コンテナの中に入っているので、ホストへのインストールは不要です。

## セットアップ

```shell
git clone https://github.com/r2katayama/laravel_go.git
cd laravel_go

# 環境変数ファイルを作る
cp .env.example .env

# フロントエンドの依存を入れ、アプリケーションキーを生成する
docker compose run --rm --no-deps app npm install
docker compose run --rm --no-deps app laravel key:generate

# 起動してテーブルを作る
docker compose up -d
docker compose exec app laravel migrate
```

初回の起動は Go のビルドに少し時間がかかります。`docker compose logs -f app` で `Server running` と表示されたら準備完了です。

コンテナはホストのユーザーと同じ UID / GID(既定は 1000)で動きます。ホスト側の値が違う場合は、ビルド時に指定してください。

```shell
docker compose build --build-arg UID=$(id -u) --build-arg GID=$(id -g)
```

## アクセス先

| 対象 | URL / 接続先 |
| --- | --- |
| ToDo アプリ | http://localhost:8104/todos |
| トップページ(雛形の Welcome) | http://localhost:8104 |
| Vite 開発サーバ | http://localhost:5181 |
| MySQL | `localhost:33085`(データベース `laravel` / ユーザー `laravel` / パスワード `secret`) |

コンテナ内から MySQL に接続するときのホスト名は `db` です。ポートを変える場合は `compose.yaml`、`.env`、`vite.config.ts` を合わせて変更します。

## よく使うコマンド

コマンドはすべて `app` コンテナの中で実行します。

```shell
# 起動 / 停止
docker compose up -d
docker compose down

# ログ(サーバ、キューワーカー、Vite)
docker compose logs -f app

# マイグレーション
docker compose exec app laravel migrate

# ルート一覧
docker compose exec app laravel route:list

# テスト
docker compose exec app go test ./...

# Go の静的検査と整形
docker compose exec app go vet ./...
docker compose exec app gofmt -w .

# フロントエンドの型チェック、lint と整形
docker compose exec app npm run types:check
docker compose exec app npm run check
docker compose exec app npm run check:fix
```

`app` コンテナは `laravel dev` を実行しています。Go のファイルや `.env` を保存するとサーバが自動で再起動し、`resources/` 配下の変更はブラウザに即時反映されます。

## ディレクトリ構成

```
.
├── bootstrap/          アプリケーションの組み立て(ルート、ミドルウェア、DB ドライバなど)
├── routes/             ルート定義
├── handlers/           リクエストハンドラ(リソースごとのパッケージ)
│   ├── todos/            一覧・追加・削除
│   └── completedtodos/   完了にする・未完了に戻す
├── domain/             業務ルール(純粋な関数)
├── models/             データベースモデル
├── database/           マイグレーション、ファクトリ、シーダー
├── resources/
│   ├── js/pages/       Inertia のページコンポーネント(React)
│   ├── css/            Tailwind CSS のエントリ
│   └── views/          ルートの HTML テンプレート
├── tests/feature/      HTTP の機能テスト
├── docker/             Dockerfile と MySQL の初期化 SQL
└── compose.yaml
```

## 設計方針

- **業務ルールは `domain/` に集める。** タイトルの制約や完了日時の決め方は、フレームワークにも DB にも依存しない純粋な関数として書きます。現在時刻などは呼び出し側が引数で渡します。
- **ハンドラは薄く保つ。** 入力の検証、ドメイン関数の呼び出し、保存、レスポンスの返却だけを行います。
- **永続化は `models/` を直接使う。** Repository などの間接層は、必要になるまで作りません。
- **標準の CRUD に収まらない操作はサブリソースにする。** 完了の切り替えは `/todos/{todo}/completion` への `POST` / `DELETE` として、専用のハンドラパッケージに分けています。

AI コーディングエージェント向けの詳しい規約は [AGENTS.md](AGENTS.md) にあります。

## ルート

| メソッド | パス | 内容 |
| --- | --- | --- |
| GET | `/todos` | 一覧 |
| POST | `/todos` | 追加 |
| DELETE | `/todos/{todo}` | 削除 |
| POST | `/todos/{todo}/completion` | 完了にする |
| DELETE | `/todos/{todo}/completion` | 未完了に戻す |

## テスト

- `domain/*_test.go` — 業務ルールの単体テスト(正常系・境界値・異常系)
- `tests/feature/` — 実際の MySQL に対する HTTP の機能テスト

機能テストは開発用のデータベースを使わず、`laravel_test_1` のようなテスト用データベースを自動で作成します。各テストはロールバックされるトランザクションの中で動くため、データは残りません。

## ライセンス

[MIT ライセンス](LICENSE.md)
