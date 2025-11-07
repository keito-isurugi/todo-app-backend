-- サンプルTODOデータを挿入（開発・テスト環境用）
INSERT INTO todos (title, description, status, priority, due_date) VALUES
(
    'プロジェクトキックオフミーティング',
    'チーム全体で今期の目標を共有する。アジェンダ：目標設定、役割分担、スケジュール確認',
    'DONE',
    'HIGH',
    '2025-10-25 10:00:00+09'
),
(
    'データベース設計書作成',
    'TODO管理アプリのデータベーススキーマ設計書を作成。テーブル定義、インデックス設計、マイグレーション戦略を含む',
    'DONE',
    'HIGH',
    '2025-10-30 18:00:00+09'
),
(
    'REST API実装',
    'Echo + GORMでCRUD APIを実装。エンドポイント：GET/POST/PUT/DELETE /api/v1/todos',
    'IN_PROGRESS',
    'HIGH',
    '2025-11-05 23:59:59+09'
),
(
    'GraphQL API実装',
    'gqlgenを使用してGraphQL APIを実装。スキーマ定義、リゾルバー実装、GraphQL Playground設定',
    'TODO',
    'MEDIUM',
    '2025-11-10 23:59:59+09'
),
(
    'gRPC API実装',
    'Protocol BuffersとgRPCでAPIを実装。.protoファイル定義、サービス実装、クライアントサンプル作成',
    'TODO',
    'MEDIUM',
    '2025-11-15 23:59:59+09'
),
(
    '単体テスト作成',
    'すべてのユースケース層とリポジトリ層の単体テストを作成。テストカバレッジ80%以上を目指す',
    'TODO',
    'MEDIUM',
    NULL
),
(
    'API比較記事執筆',
    'REST vs GraphQL vs gRPCの比較記事を執筆。パフォーマンス、開発体験、使いやすさの観点で比較',
    'TODO',
    'LOW',
    NULL
),
(
    'Swagger仕様書生成',
    'SwaggoでOpenAPI 3.0仕様書を自動生成。すべてのエンドポイントにアノテーションを追加',
    'TODO',
    'MEDIUM',
    '2025-11-08 23:59:59+09'
),
(
    'CI/CDパイプライン構築',
    'GitHub ActionsでCI/CDを構築。テスト自動実行、Linter、ビルド、デプロイを自動化',
    'TODO',
    'LOW',
    NULL
),
(
    'エラーハンドリング統一',
    '一貫性のあるエラーハンドリングを実装。エラーコード、メッセージ、HTTPステータスの標準化',
    'IN_PROGRESS',
    'HIGH',
    '2025-11-03 23:59:59+09'
);
