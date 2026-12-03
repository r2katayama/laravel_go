---
name: auth-and-authorization
description: Laravel for Go で、認証、ログインフロー、セッション/リクエストガード、ポリシー、権限チェックを実装する。ログイン、ユーザー登録、ログアウト、保護されたルート、ポリシー、メール確認、パスワードリセット、ソーシャルログインに取り組むときに使う。
---

# 認証と認可

詳細は、インストール済みフレームワークのドキュメント(場所は `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` で調べる)を参照する: `authentication.md`、`authorization.md`、`passwords.md`、`verification.md`、`social-login.md`。

## 認証

- `models/user.go` のユーザーモデルは、`ID`、`Password`、`RememberToken` を提供する。`Password` と `RememberToken`(およびその他の秘密のフィールド)には必ず `json:"-"` を付けたままにし、Inertia の props や JSON レスポンスに漏れないようにする。
- `auth.Session[models.User]{}` は、`bootstrap/app.go` で `m.Web` に追加されている。1つの `User` 型に対してセッションミドルウェアを1つ登録する。ロール(admin など)は、ガードを追加するのではなく、`User` 上で表現してポリシーでチェックする。
- サインイン中のユーザーは `models.CurrentUser(r)` で取得する(ゲストの場合は `nil` を返す)。ルートグループは認証ミドルウェアで保護する。ハンドラの中でセッションチェックを自前で書かない。
- 認証の中核となるルートには名前を付ける(`.Name("login")` など)。ゲストのリダイレクト、パスワードリセット、メール確認のリンクが正しい URL に解決されるようにするためである。
- ログイン、パスワードリセット、メール確認のエンドポイントにはレート制限をかける。

## 認可とポリシー

- 認証は認可ではなく、バリデーションも認可ではない。保護されたアクションでは、必ず権限を明示的にチェックする。テナント間の分離のために、レコードが存在するかどうかを明かすべきでない場合は、`403` より `404` を選ぶ。
- ポリシーは、`auth.Ability[models.User]` を返す関数として、`models/<model>.go` のモデルのすぐ下に定義する(プロジェクトがすでに `policies/` パッケージを使っている場合は `policies/<model>.go` に定義する)。
- 真偽値のチェックには `auth.Allow(condition)` を返し、独自の拒否メッセージが必要なときは `auth.Deny("...")` を返す。
- ハンドラでは `if err := auth.Authorize(r, ...); err != nil { return web.Fail(err) }` でアビリティをチェックする。または、フォーム構造体の `Authorize` メソッドで直接認可する。

```go
// models/post.go(Post 構造体の下)
func UpdatePost(post *Post) auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}

func DeletePost(post *Post) auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}
```
