# 技術スタック（フロント+BFF）

## このドキュメントについて

**対象読者**: フロントエンド開発者、アーキテクト

**目的**:
このドキュメントは、フロントエンド・BFFの技術選定理由、設計思想、プロジェクト構成を理解するためのものです。
新しい機能を実装する際に、どのディレクトリにどのようなコードを配置すべきかの指針となります。

**関連ドキュメント**:

- システム全体像: [../architecture.md](../architecture.md)
- バックエンドスタック: [back_stack.md](back_stack.md)
- API仕様: [../api/bff.md](../api/bff.md)、[../api/grpc.md](../api/grpc.md)

## 設計思想

### Feature-Based Architecture

各機能（Feature）は独立したディレクトリに配置され、以下の要素を含みます：

- components: その機能専用のUIコンポーネント
- hooks: その機能で使用するカスタムフック
- models: TypeScript型定義やビジネスロジック

この構成により、機能ごとの凝集度が高く、保守性が向上します。

### Protocol Buffers

- lib/protogen/: bufで生成されたTypeScriptコード

bufツールにより、Protocol BuffersからTypeScriptコードを自動生成し、フロントエンドとバックエンド間の型安全な通信を実現します。

### Container/Presentational Pattern

UIコンポーネントをロジックと表示で分離するパターン：

- Container Component: データ取得とロジック処理を担当、カスタムフックを使用
- Presentational Component: 表示のみを担当、propsで受け取ったデータを描画

この分離により、コンポーネントの再利用性とテスタビリティが向上します。

## 技術スタック

- フレームワーク
  - [Next.js](https://nextjs.org) 16+: App Routerによるファイルベースルーティング、Server ComponentsによるSSR、API RoutesによるBFF実装
  - [React](https://react.dev) 19+: UIコンポーネント構築、Server Components対応、並行レンダリング機能

- 言語
  - [TypeScript](https://www.typescriptlang.org): コンパイル時の型安全性、IDE補完、Protocol Buffers統合

- gRPC通信
  - [@connectrpc/connect](https://connectrpc.com): ブラウザ・Node.js両対応のgRPCクライアント、TypeScript統合
  - [@connectrpc/connect-node](https://connectrpc.com): Next.js API RoutesでのHTTP/2通信、双方向ストリーミング対応
  - [@bufbuild/protobuf](https://github.com/bufbuild/protobuf-es): Protocol Buffersメッセージのシリアライズ/デシリアライズ
  - [@bufbuild/protoc-gen-es](https://github.com/bufbuild/protobuf-es): Protocol BuffersからTypeScriptコードの自動生成

- 認証・セッション
  - （将来導入予定）

- UI・スタイリング
  - [Tailwind CSS](https://tailwindcss.com): ユーティリティファーストCSS、レスポンシブ対応、ダークモード対応

- 状態管理・データフェッチ
  - （必要に応じて導入）

- フォーム・バリデーション
  - （必要に応じて導入）

- ユーティリティ
  - [date-fns](https://date-fns.org): 軽量な日付操作ライブラリ、ツリーシェイキング対応
  - [clsx](https://github.com/lukeed/clsx): 条件付きクラス名の生成、TypeScript対応

- 開発ツール
  - [Biome](https://biomejs.dev): リンター・フォーマッター統合ツール、高速（Rust製）
  - [Bun](https://bun.sh): 高速パッケージマネージャー、Node.js互換ランタイム
  - [TypeScript](https://www.typescriptlang.org): 型チェック、エディタ統合

## ディレクトリ構成

```txt
web/
├── src/
│   ├── app/                   # App Router
│   │   └── api/               # BFF API Routes
│   │       └── health/
│   │           └── route.ts
│   └── lib/                   # ライブラリ・ユーティリティ
│       └── protogen/          # 生成されたProtocol Buffers
│
└── public/                    # 静的ファイル
```
