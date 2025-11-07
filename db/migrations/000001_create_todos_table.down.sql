-- トリガーを削除
DROP TRIGGER IF EXISTS update_todos_updated_at ON todos;

-- トリガー関数を削除
DROP FUNCTION IF EXISTS update_updated_at_column();

-- todosテーブルを削除（CASCADEで関連データも削除）
DROP TABLE IF EXISTS todos CASCADE;

-- UUID拡張を削除（他のテーブルで使用していない場合のみコメント解除）
-- DROP EXTENSION IF EXISTS "uuid-ossp";
