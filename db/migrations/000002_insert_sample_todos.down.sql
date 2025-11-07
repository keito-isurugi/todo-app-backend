-- サンプルTODOデータを削除
-- 注意: 本番環境では実行しないこと

-- 特定のタイトルに基づいてサンプルデータを削除
DELETE FROM todos WHERE title IN (
    'プロジェクトキックオフミーティング',
    'データベース設計書作成',
    'REST API実装',
    'GraphQL API実装',
    'gRPC API実装',
    '単体テスト作成',
    'API比較記事執筆',
    'Swagger仕様書生成',
    'CI/CDパイプライン構築',
    'エラーハンドリング統一'
);

-- または、すべてのデータを削除する場合（開発環境のみ）
-- TRUNCATE TABLE todos RESTART IDENTITY CASCADE;
