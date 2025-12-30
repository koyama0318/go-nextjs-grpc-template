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
- proto-bundle/: proto定義のコピー（参照用）

bufツールにより、Protocol BuffersからTypeScriptコードを自動生成し、フロントエンドとバックエンド間の型安全な通信を実現します。

### Container/Presentational Pattern

UIコンポーネントをロジックと表示で分離するパターン：

- Container Component: データ取得とロジック処理を担当、カスタムフックを使用
- Presentational Component: 表示のみを担当、propsで受け取ったデータを描画

この分離により、コンポーネントの再利用性とテスタビリティが向上します。

## 技術スタック

- フレームワーク
  - [Next.js](https://nextjs.org) 14+: App Routerによるファイルベースルーティング、Server ComponentsによるSSR、API RoutesによるBFF実装
  - [React](https://react.dev) 18+: UIコンポーネント構築、Server Components対応、並行レンダリング機能

- 言語
  - [TypeScript](https://www.typescriptlang.org): コンパイル時の型安全性、IDE補完、Protocol Buffers統合

- gRPC通信
  - [@connectrpc/connect](https://connectrpc.com): ブラウザ・Node.js両対応のgRPCクライアント、TypeScript統合
  - [@connectrpc/connect-node](https://connectrpc.com): Next.js API RoutesでのHTTP/2通信、双方向ストリーミング対応
  - [@bufbuild/protobuf](https://github.com/bufbuild/protobuf-es): Protocol Buffersメッセージのシリアライズ/デシリアライズ
  - [@bufbuild/protoc-gen-es](https://github.com/bufbuild/protobuf-es): Protocol BuffersからTypeScriptコードの自動生成

- 認証・セッション
  - [@aws-sdk/client-cognito-identity-provider](https://docs.aws.amazon.com/AWSJavaScriptSDK/v3/latest/clients/client-cognito-identity-provider): Cognito認証操作（SignUp、InitiateAuth、GlobalSignOut）
  - [@aws-sdk/client-dynamodb](https://docs.aws.amazon.com/AWSJavaScriptSDK/v3/latest/clients/client-dynamodb): DynamoDBへの低レベルアクセス
  - [@aws-sdk/lib-dynamodb](https://docs.aws.amazon.com/AWSJavaScriptSDK/v3/latest/modules/_aws_sdk_lib_dynamodb): DynamoDB Document Client、JavaScriptオブジェクトとの相互変換
  - [jose](https://github.com/panva/jose): CognitoトークンのJWT検証、署名検証

- UI・スタイリング
  - [Tailwind CSS](https://tailwindcss.com): ユーティリティファーストCSS、レスポンシブ対応、ダークモード対応
  - [shadcn/ui](https://ui.shadcn.com): 再利用可能なUIコンポーネントライブラリ、Tailwind統合、WAI-ARIA準拠
  - [Lucide React](https://lucide.dev): モダンなアイコンライブラリ、軽量、TypeScript対応

- 状態管理・データフェッチ
  - [TanStack Query (React Query)](https://tanstack.com/query): サーバー状態管理、API呼び出しのキャッシング、自動リフェッチ
  - [Zustand](https://github.com/pmndrs/zustand)（オプション）: クライアント状態管理、軽量、TypeScript統合

- フォーム・バリデーション
  - [React Hook Form](https://react-hook-form.com): パフォーマンスに優れたフォーム管理、非制御コンポーネント
  - [Zod](https://zod.dev): TypeScript-firstのスキーマバリデーション、型推論、合成可能なスキーマ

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
│   ├── app/                  # App Router
│   │   ├── api/              # BFF API Routes
│   │   │   ├── auth/         # 認証関連API
│   │   │   └── me/           # ユーザー情報API
│   │   ├── login/            # ログインページ
│   │   ├── signup/           # サインアップページ
│   │   └── me/               # マイページ
│   │
│   ├── features/             # 機能別モジュール
│   │   ├── auth/             # 認証機能
│   │   │   └── components/
│   │   ├── todo/             # Todo機能
│   │   │   ├── components/
│   │   │   ├── hooks/
│   │   │   └── models/
│   │   └── user-profile/     # ユーザープロフィール機能
│   │       ├── components/
│   │       ├── hooks/
│   │       └── models/
│   │
│   ├── lib/                   # ライブラリ・ユーティリティ
│   │   ├── auth-service/     # 認証サービス
│   │   ├── grpc/             # gRPCクライアント
│   │   ├── middleware/       # Next.jsミドルウェア
│   │   ├── protogen/         # 生成されたProtocol Buffers
│   │   └── session/          # セッション管理
│   │
│   ├── shared/                # 共通モジュール
│   │   ├── domain/           # ドメインモデル
│   │   ├── hooks/            # 共通フック
│   │   ├── lib/              # 共通ライブラリ
│   │   └── schema/           # バリデーションスキーマ
│   │
│   └── ui-components/        # UIコンポーネント（shadcn/ui）
│
├── proto-bundle/              # Protocol Buffers定義（コピー）
└── public/                    # 静的ファイル
```
