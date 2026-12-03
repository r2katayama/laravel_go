---
name: queues-and-workflows
description: Laravel for Go で、キュージョブ、耐久性のあるワークフロー、イベント、リスナー、スケジュールされたタスク、バックグラウンド処理を構築する。ジョブ、ワークフロー、イベント、リスナー、スケジュールされたタスクを追加するときに使う。
---

# キュー、ワークフロー、イベント、スケジューリング

詳細は、インストール済みフレームワークのドキュメント(場所は `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` で調べる)を参照する: `queues.md`、`workflows.md`、`events.md`、`scheduling.md`、`tasks.md`。

## 適切なプリミティブを選ぶ

- リクエストの goroutine から切り離し、リトライと耐久性を持たせて実行すべき処理(Webhook の送信、アップロードの処理、エクスポートの生成)には、キュージョブ(`jobs/`)を使う。
- 数時間から数日にわたる、ステップ間でスリープする、あるいは外部からのコールバック/Webhook を待って一時停止するような、長時間実行される複数ステップの処理には、ワークフロー(`workflows/`)を使う。
- 主となるアクションから副作用を切り離すには、イベント(`events/`)とリスナー(`listeners/`)を使う(例: `OrderPlaced` が領収書メールの送信と監査ログの記録を引き起こす)。
- クラッシュ時の耐久性もリトライも必要としない、プロセス内の軽量なバックグラウンド処理には、`r.Background(...)` または `tasks.md` を使う。

## 重大な落とし穴と規約

- Laravel for Go はファイルを自動検出しない。すべてのジョブを `jobs.All` に、すべてのワークフローを `workflows.All` に(さらに `bootstrap.Options` に配線する)、すべてのリスナーを `listeners.All` に、すべてのコマンドを `commands.All` に列挙しなければならない。リスナーの登録を忘れると、エラーも出ずに何も起こらない。
- ジョブは `laravel make:job ProcessPodcast` で生成する(このコマンドはジョブを `jobs.All` に追加する)。ジョブは、公開されたデータフィールドと `Handle(ctx context.Context) error` メソッドを持つ構造体である。
- ジョブのモデルフィールドには `queue:"model"` タグを付け、モデルの ID だけを保存して、ワーカーの実行時に最新のデータを取得し直すようにする。そうしない場合は、JSON にシリアライズできるプレーンな値か ID を持たせる(データベース接続や `*web.Request` は決して持たせない)。
- データベースをバックエンドとするキューやワークフローを使う場合は、`database/migrations/migrations.go` に `queue.CreateTables` または `workflow.CreateTables` を登録する(新規のアプリケーションには、デフォルトではワークフローのテーブルが含まれていない)。
- ワークフローでは、`Handle(run *workflow.Run) error` をリプレイをまたいで決定的に保つ。すべての副作用や非決定的な読み取りを `run.Do` / `run.Step` の中に包み、中断には `run.Sleep(...)` または待機を使う。`time.Sleep` でワーカーの goroutine をブロックしない。
- `commands/schedule.go` のスケジュールされたコールバックは薄く保つ。ジョブをディスパッチするか、アクション関数を呼び出すようにし、`schedule:run` を実行せずに `client.Attempt` や `client.Context()` で中身のロジックを直接テストできるようにする。
- テストでは、`queued := queuetest.New(client)` でフェイクにしない限り、デフォルトですべてのジョブが `sync` コネクションに回されることを覚えておく。

```go
// jobs/process_podcast.go
package jobs

import (
	"context"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type ProcessPodcast struct {
	PodcastID int64
}

func (j ProcessPodcast) Handle(ctx context.Context) error {
	podcast, err := model.Find[models.Podcast](ctx, j.PodcastID)
	if err != nil {
		return err
	}

	return actions.ProcessPodcast(ctx, &podcast)
}
```
