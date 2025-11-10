# マイグレーションガイド

## 概要

このドキュメントは、TODO管理アプリケーションのデータベースマイグレーションの実行方法と管理方法を説明します。

## マイグレーションツール

**golang-migrate/migrate** を使用しています。
- 公式: https://github.com/golang-migrate/migrate
- バージョン管理された順次マイグレーション
- Up/Downマイグレーションのサポート

## マイグレーションファイル

### ファイル構成

```
db/migrations/
├── 000001_create_todos_table.up.sql      # todosテーブル作成（Up）
├── 000001_create_todos_table.down.sql    # todosテーブル削除（Down）
├── 000002_insert_sample_todos.up.sql     # サンプルデータ挿入（Up）
└── 000002_insert_sample_todos.down.sql   # サンプルデータ削除（Down）
```

### 命名規則

```
{version}_{name}.{direction}.sql

例:
- 000001_create_todos_table.up.sql
- 000001_create_todos_table.down.sql
```

- **version**: 6桁の連番（000001, 000002, ...）
- **name**: マイグレーションの内容を示すスネークケース
- **direction**: up（適用）またはdown（ロールバック）

## マイグレーション内容

### 000001: todosテーブル作成

**Up Migration:**
1. UUID拡張の有効化
2. todosテーブルの作成
   - 9カラム（id, title, description, status, priority, due_date, created_at, updated_at, deleted_at）
   - 5つのCHECK制約
3. 7つのインデックス作成
4. updated_at自動更新トリガー
5. テーブル/カラムコメント

**Down Migration:**
1. トリガー削除
2. トリガー関数削除
3. todosテーブル削除

### 000002: サンプルデータ挿入

**Up Migration:**
- 10件のサンプルTODOデータを挿入
- 開発・テスト環境用

**Down Migration:**
- サンプルデータを削除

## マイグレーション実行方法

### 1. Docker経由で実行（推奨）

#### すべてのマイグレーションを適用

```bash
docker run --rm \
  -v "$(pwd)/db/migrations:/migrations" \
  --network todo-app-backend_todo-app-network \
  migrate/migrate \
  -path=/migrations/ \
  -database "postgresql://postgres:postgres@postgres:5432/todo_app?sslmode=disable" \
  up
```

#### 特定のバージョンまで適用

```bash
# バージョン1まで適用
docker run --rm \
  -v "$(pwd)/db/migrations:/migrations" \
  --network todo-app-backend_todo-app-network \
  migrate/migrate \
  -path=/migrations/ \
  -database "postgresql://postgres:postgres@postgres:5432/todo_app?sslmode=disable" \
  goto 1
```

#### ロールバック（最後のマイグレーションを戻す）

```bash
docker run --rm \
  -v "$(pwd)/db/migrations:/migrations" \
  --network todo-app-backend_todo-app-network \
  migrate/migrate \
  -path=/migrations/ \
  -database "postgresql://postgres:postgres@postgres:5432/todo_app?sslmode=disable" \
  down 1
```

#### 現在のバージョン確認

```bash
docker run --rm \
  -v "$(pwd)/db/migrations:/migrations" \
  --network todo-app-backend_todo-app-network \
  migrate/migrate \
  -path=/migrations/ \
  -database "postgresql://postgres:postgres@postgres:5432/todo_app?sslmode=disable" \
  version
```

### 2. Makefileコマンド（migrate CLIインストール後）

```bash
# マイグレーションツールのインストール
make setup

# すべて適用
make migrate-up

# ロールバック
make migrate-down

# バージョン確認
make migrate-version

# 新しいマイグレーション作成
make migrate-create name=add_tags_table
```

## マイグレーション実行結果

### 実行ログ例

```
1/u create_todos_table (24.916458ms)
2/u insert_sample_todos (33.814541ms)
```

### テーブル構造確認

```sql
\d todos
```

**出力:**
```
Table "public.todos"
   Column    |           Type           | Collation | Nullable |           Default
-------------+--------------------------+-----------+----------+-----------------------------
 id          | uuid                     |           | not null | uuid_generate_v4()
 title       | character varying(100)   |           | not null |
 description | text                     |           |          |
 status      | character varying(20)    |           | not null | 'TODO'::character varying
 priority    | character varying(10)    |           | not null | 'MEDIUM'::character varying
 due_date    | timestamp with time zone |           |          |
 created_at  | timestamp with time zone |           | not null | CURRENT_TIMESTAMP
 updated_at  | timestamp with time zone |           | not null | CURRENT_TIMESTAMP
 deleted_at  | timestamp with time zone |           |          |

Indexes:
    "todos_pkey" PRIMARY KEY, btree (id)
    "idx_todos_created_at" btree (created_at DESC) WHERE deleted_at IS NULL
    "idx_todos_deleted_at" btree (deleted_at)
    "idx_todos_due_date" btree (due_date) WHERE deleted_at IS NULL AND due_date IS NOT NULL
    "idx_todos_priority" btree (priority) WHERE deleted_at IS NULL
    "idx_todos_status" btree (status) WHERE deleted_at IS NULL
    "idx_todos_status_priority" btree (status, priority) WHERE deleted_at IS NULL
    "idx_todos_updated_at" btree (updated_at DESC) WHERE deleted_at IS NULL

Check constraints:
    "chk_description_length" CHECK (description IS NULL OR length(description) <= 1000)
    "chk_priority_values" CHECK (priority::text = ANY (ARRAY['LOW', 'MEDIUM', 'HIGH']))
    "chk_status_values" CHECK (status::text = ANY (ARRAY['TODO', 'IN_PROGRESS', 'DONE']))
    "chk_title_length" CHECK (length(title::text) <= 100)
    "chk_title_not_empty" CHECK (length(TRIM(BOTH FROM title)) > 0)

Triggers:
    update_todos_updated_at BEFORE UPDATE ON todos FOR EACH ROW EXECUTE FUNCTION update_updated_at_column()
```

### データ確認

```sql
SELECT id, title, status, priority, due_date
FROM todos
ORDER BY created_at;
```

**サンプルデータ（10件）:**
| タイトル | ステータス | 優先度 |
|---------|-----------|-------|
| プロジェクトキックオフミーティング | DONE | HIGH |
| データベース設計書作成 | DONE | HIGH |
| REST API実装 | IN_PROGRESS | HIGH |
| GraphQL API実装 | TODO | MEDIUM |
| gRPC API実装 | TODO | MEDIUM |
| 単体テスト作成 | TODO | MEDIUM |
| API比較記事執筆 | TODO | LOW |
| Swagger仕様書生成 | TODO | MEDIUM |
| CI/CDパイプライン構築 | TODO | LOW |
| エラーハンドリング統一 | IN_PROGRESS | HIGH |

### 統計情報

```sql
SELECT status, priority, COUNT(*) as count
FROM todos
WHERE deleted_at IS NULL
GROUP BY status, priority
ORDER BY status, priority;
```

**結果:**
```
   status    | priority | count
-------------+----------+-------
 DONE        | HIGH     |     2
 IN_PROGRESS | HIGH     |     2
 TODO        | LOW      |     2
 TODO        | MEDIUM   |     4
```

## トラブルシューティング

### エラー: "dial tcp: lookup postgres"

**原因:** Dockerネットワークが正しく指定されていない

**解決:**
```bash
# ネットワーク名を確認
docker network ls | grep todo

# 正しいネットワーク名を使用
--network todo-app-backend_todo-app-network
```

### エラー: "Dirty database version"

**原因:** 前回のマイグレーションが失敗して中途半端な状態

**解決:**
```bash
# 現在のバージョンを確認
docker run --rm ... migrate/migrate ... version

# 強制的にバージョンを設定
docker run --rm ... migrate/migrate ... force {version}

# または、データベースをリセット
docker compose exec postgres psql -U postgres -d todo_app -c "DROP TABLE IF EXISTS schema_migrations CASCADE;"
```

### マイグレーションを最初からやり直す

```bash
# すべてロールバック
docker run --rm ... migrate/migrate ... down -all

# または、テーブルを直接削除
docker compose exec postgres psql -U postgres -d todo_app -c "
  DROP TABLE IF EXISTS todos CASCADE;
  DROP TABLE IF EXISTS schema_migrations CASCADE;
"

# マイグレーションを再実行
docker run --rm ... migrate/migrate ... up
```

## 新しいマイグレーションの作成

### 1. 手動作成

```bash
# ファイル作成
touch db/migrations/000003_add_user_id_to_todos.up.sql
touch db/migrations/000003_add_user_id_to_todos.down.sql
```

### 2. Makefileで作成（migrate CLIインストール後）

```bash
make migrate-create name=add_user_id_to_todos
```

### 3. マイグレーションファイルの記述

**Up Migration (000003_add_user_id_to_todos.up.sql):**
```sql
-- user_idカラム追加
ALTER TABLE todos ADD COLUMN user_id UUID;

-- インデックス作成
CREATE INDEX idx_todos_user_id ON todos(user_id) WHERE deleted_at IS NULL;

-- コメント追加
COMMENT ON COLUMN todos.user_id IS 'TODOの所有者（usersテーブル参照）';
```

**Down Migration (000003_add_user_id_to_todos.down.sql):**
```sql
-- インデックス削除
DROP INDEX IF EXISTS idx_todos_user_id;

-- カラム削除
ALTER TABLE todos DROP COLUMN IF EXISTS user_id;
```

## ベストプラクティス

### ✅ DO（推奨）

1. **常にUp/Down両方を作成**
   - ロールバック可能な状態を保つ

2. **小さく分割**
   - 1つのマイグレーションに1つの変更

3. **テスト環境で確認**
   - 本番適用前に開発環境でテスト

4. **バックアップ**
   - 本番環境では事前にバックアップ

5. **トランザクション**
   - 可能な限りトランザクション内で実行

### ❌ DON'T（非推奨）

1. **既存のマイグレーションを編集しない**
   - 一度適用したマイグレーションは変更しない
   - 新しいマイグレーションで修正

2. **データ損失の危険性**
   - DROP TABLEやTRUNCATEは慎重に
   - 本番環境では特に注意

3. **ロールバックなし**
   - Downマイグレーションを省略しない

4. **直接SQLでスキーマ変更**
   - 必ずマイグレーションファイル経由で変更

## 環境別の運用

### 開発環境

```bash
# サンプルデータ含めてすべて適用
make migrate-up
```

### ステージング環境

```bash
# サンプルデータは除外（マイグレーション1のみ）
docker run --rm ... migrate/migrate ... goto 1
```

### 本番環境

```bash
# 慎重に1つずつ適用
docker run --rm ... migrate/migrate ... up 1

# 確認
docker run --rm ... migrate/migrate ... version

# 問題なければ次へ
docker run --rm ... migrate/migrate ... up 1
```

## まとめ

✅ **マイグレーションファイル作成完了**
- 000001: todosテーブル作成
- 000002: サンプルデータ挿入

✅ **実行確認完了**
- テーブル構造: 正常
- インデックス: 7個作成済み
- CHECK制約: 5個適用済み
- トリガー: 自動更新機能動作中
- サンプルデータ: 10件挿入済み

✅ **ドキュメント整備完了**
- マイグレーション実行方法
- トラブルシューティング
- ベストプラクティス

## 参考リンク

- [golang-migrate Documentation](https://github.com/golang-migrate/migrate)
- [データベーススキーマ設計書](./database-schema.md)
- [要件定義書](./requirements.md)
