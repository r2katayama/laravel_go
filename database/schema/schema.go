// Package schema は schema:dump が書き出すスキーマダンプ(default-schema.sql など)を
// 埋め込む。schema:dump --prune でマイグレーションを削除した後も、migrate が
// バイナリだけで新しいデータベースを構築できるようにするため。
package schema

import "embed"

// Dumps はアプリケーションのスキーマダンプを保持する。
//
//go:embed *
var Dumps embed.FS
