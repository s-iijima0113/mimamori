# CLAUDE.md — LINE見守りサービス

> このファイルはAIコーディングアシスタント（Claude Code等）向けのプロジェクト概要ドキュメントです。
> 実装の判断に迷ったときは必ずここに立ち返ってください。

---

## プロジェクト概要

遠方に住む子供（40〜60代）が、離れて暮らす高齢の親（60〜80代）のスマホ活動を自動で監視し、
異変があった場合にLINEグループへ段階的に通知するサービス。

**親の操作負担ゼロ・LINEだけで完結** が最重要原則。

### MVP期間
2週間（1人開発・副業）

---

## 技術スタック

| レイヤー | 技術 | 用途 |
|---|---|---|
| 親デバイス | Tasker（Android） | 画面ON/OFF検知 → HTTP POST |
| バックエンド | Go 1.22+ | APIサーバー・バッチ処理 |
| DB | PostgreSQL 15 | Railway提供のマネージドDB |
| ホスティング | Railway | バックエンド＋DB一体運用 |
| 通知 | LINE Messaging API | グループチャットへのメッセージ送受信 |
| AI | Claude API (claude-sonnet-4-20250514) | 自然文の通知メッセージ生成 |

---

## ディレクトリ構成

```
mimamorinavi/
├── CLAUDE.md               # このファイル
├── README.md
├── go.mod
├── go.sum
├── .env.example            # 環境変数のサンプル（.envは.gitignoreで除外）
├── .gitignore
│
├── cmd/
│   └── server/
│       └── main.go         # エントリーポイント（ルーティング・サーバー起動）
│
├── internal/
│   ├── handler/            # HTTPハンドラ（リクエスト受付・レスポンス返却）
│   │   ├── activity.go     # POST /activity（Taskerからの画面ON/OFF受信）
│   │   ├── webhook.go      # POST /webhook（LINEからのメッセージ受信）
│   │   └── health.go       # GET /health（Railway用ヘルスチェック）
│   │
│   ├── service/            # ビジネスロジック
│   │   ├── activity.go     # last_active_at更新・last_trigger処理
│   │   ├── alert.go        # 段階的通知ロジック（sent_atベース）
│   │   ├── resolve.go      # 異変解除処理
│   │   └── summary.go      # 月次サマリー生成・送信
│   │
│   ├── repository/         # DB操作（SQLのみ・ORMは使わない）
│   │   ├── member.go
│   │   ├── family.go
│   │   └── log.go
│   │
│   ├── line/               # LINE Messaging APIクライアント
│   │   └── client.go
│   │
│   ├── claude/             # Claude APIクライアント
│   │   └── client.go
│   │
│   ├── scheduler/          # 定期チェックバッチ（goroutine）
│   │   └── watcher.go      # 毎時起動・アラートチェック＋月次サマリーチェック
│   │
│   └── model/              # 型定義
│       └── model.go
│
├── db/
│   └── schema.sql          # テーブル定義（マスターソース）
│
└── deploy/
    └── railway.toml        # Railwayデプロイ設定
```

---

## 主要データモデル

### MVPのスキーマ

```sql
-- ファミリー（LINEグループ単位）
families:
  id, line_group_id,
  monthly_summary_sent_at   -- 月次サマリーを最後に送った日時

-- 見守られる親メンバー
members:
  id, family_id, name,
  last_active_at,                              -- Taskerが更新
  last_trigger ("line_reply"|"screen_on"|null),-- 解除トリガー種別
  alert1_sent_at,                              -- 1段目通知（親向け）を送った日時
  alert2_sent_at,                              -- 2段目通知（子供向け）を送った日時
  alert_hours (default: 24),                   -- 【将来拡張用】1段目の閾値時間
  tasker_token                                 -- Taskerからの認証トークン

-- 活動ログ（月次サマリーの集計にも使用）
logs:
  id, member_id, event ("screen_on"|"screen_off"), timestamp
```

### 将来：アラート時間をユーザー設定可能にする場合

MVPの `alert_hours` カラムをシードに、以下の2テーブル構成へ移行する。

```sql
-- アラートのルール定義（ユーザーが設定）
alert_rules:
  id, member_id,
  threshold_hours,     -- 何時間後に送るか（例：24, 36）
  target,              -- 'parent' | 'children'
  sort_order,          -- 段数の順序（1, 2, ...）
  is_active,
  created_at

-- 送信履歴（重複防止 + 運用ログ）
alert_logs:
  id, member_id, rule_id, sent_at
```

移行後のチェッククエリ（段数・時間が何通りでも1本のSQLで対応）：

```sql
SELECT r.*
FROM alert_rules r
JOIN members m ON m.id = r.member_id
LEFT JOIN alert_logs al
  ON al.rule_id = r.id
  AND al.sent_at > m.last_active_at  -- 最後の活動より後に送った記録があるか
WHERE r.is_active = true
  AND al.id IS NULL                  -- まだ送っていない
  AND m.last_active_at < NOW() - (r.threshold_hours * INTERVAL '1 hour');
```

活動検知時は `last_active_at` を更新するだけでよい。
`al.sent_at > m.last_active_at` の条件が自然に外れるため、`alert_logs` の削除不要。
ログは履歴として残る。

---

## 命名規則

### Go
- **パッケージ名**: 小文字・単数形（`handler`, `service`, `repository`）
- **ファイル名**: スネークケース（`activity.go`, `alert.go`）
- **型・関数名**: アッパーキャメルケース（`MemberRepository`, `SendAlert`）
- **変数名**: ローキャメルケース（`lastActiveAt`, `lineGroupID`）
- **定数**: アッパースネークケース（`DEFAULT_ALERT_HOURS`）
- **エラー変数**: `ErrXxx` 形式（`ErrMemberNotFound`）

### DB
- **テーブル名**: スネークケース・複数形（`families`, `members`, `logs`）
- **カラム名**: スネークケース（`last_active_at`, `tasker_token`）
- **インデックス名**: `idx_{table}_{column}` 形式

### API
- **エンドポイント**: スネークケース（`/activity`, `/webhook`）
- **JSONキー**: スネークケース（`member_id`, `last_active_at`）

---

## 環境変数

```env
# サーバー
PORT=8080

# DB
DATABASE_URL=postgresql://user:pass@host:5432/mimamori

# LINE
LINE_CHANNEL_SECRET=xxxx
LINE_CHANNEL_ACCESS_TOKEN=xxxx

# Claude
ANTHROPIC_API_KEY=xxxx

# 内部認証（Tasker → バックエンド）
# 各Memberのtasker_tokenをDBに保存し、リクエストヘッダーで照合
# Header: X-Tasker-Token: {token}
```

---

## 重要な設計判断

### 1. ORMを使わない
SQLを直接書く。Goの `database/sql` パッケージのみ使用。
理由：1人開発のMVPでORMの学習コストを避ける・クエリが単純なため。

### 2. スケジューラはgoroutineで内包
外部ジョブサービス不使用。`scheduler/watcher.go` が `time.Ticker` で毎時チェック。
理由：Railwayのインフラをシンプルに保つ。

### 3. alert_sent_atカラムで通知状態を管理（案B）
`alert_level` 整数値ではなく `alert1_sent_at` / `alert2_sent_at` タイムスタンプで管理。

- `IS NULL` = 未送信、`NOT NULL` = 送信済み と直感的に読める
- 「いつ送ったか」がDBを見ればわかる（運用・デバッグで有用）
- 将来 `alert_rules` + `alert_logs` へ移行する際の橋渡しになる
- 活動検知時は両カラムを `NULL` にリセットするだけ

### 4. AIメッセージは毎回生成
キャッシュしない。自然さのバリエーションがサービス価値の一部。
Claude APIエラー時はフォールバック文言をハードコードで返す。

### 5. LINEグループ単位でFamilyを管理
`line_group_id` でグループを識別。1グループ＝1家族。
Webhookの `source.groupId` で紐付け。

### 6. 月次サマリーはlogsテーブルから集計
`screen_on` / `screen_off` のタイムスタンプから起床・就寝を推定。

推定ルール：
- **起床時刻** = その日の最初の `screen_on`（対象時間帯：4:00〜11:00）
- **就寝時刻** = その日の最後の `screen_off`（対象時間帯：20:00〜翌3:00）
- 時間帯フィルターで深夜の一時的な操作を外れ値として除外

毎月1日 9:00 に前月分を集計してLINEグループへ投稿。
送信日時は `families.monthly_summary_sent_at` で管理（重複送信防止）。

---

## 段階的通知ロジック（仕様）

```
毎時チェック（scheduler/watcher.go）
│
├─ [1段目] last_active_atからalert_hours時間以上経過
│           かつ alert1_sent_at IS NULL
│   → AIが「親向けメッセージ」をグループ投稿
│   → alert1_sent_at = NOW() に更新
│
├─ [2段目] last_active_atから(alert_hours+12)時間以上経過
│           かつ alert1_sent_at IS NOT NULL
│           かつ alert2_sent_at IS NULL
│   → AIが「子供向け：電話してみますか？」をグループ投稿
│   → alert2_sent_at = NOW() に更新
│
├─ [解除] 活動検知（Tasker POST または LINE返信）
│   → last_active_at = NOW() に更新
│   → last_trigger を記録
│   → alert1_sent_at / alert2_sent_at が NOT NULL だった場合のみ
│     last_triggerの種類に応じた解除メッセージを投稿
│   → alert1_sent_at = NULL, alert2_sent_at = NULL にリセット
│
└─ [月次] 毎月1日 9:00
    → 前月のlogsを集計（起床・就寝の推定）
    → Claude APIで月次サマリーメッセージを生成・投稿
    → monthly_summary_sent_at = NOW() に更新
```

---

## 開発上の注意


- コードには何をしているのかわかるよう、コメントを記載する。
- **`.env` はgit管理外**。`railway.toml` に環境変数を直接書かない。
- **LINEのWebhook署名検証は必須**。`LINE_CHANNEL_SECRET` でHMAC-SHA256検証。
- **Taskerトークンは各Memberごとに発行**。UUIDv4推奨。セットアップ時にSatomiさんが手動でDBに登録。
- **Railway有料プランを推奨**（$5/月〜）。無料枠はスリープがあり毎時チェックの信頼性が下がる。
- **Claude APIのエラーは握りつぶさない**。フォールバックメッセージで通知は必ず送る。
- **月次サマリーの重複送信防止**。`monthly_summary_sent_at` が当月以降なら送信スキップ。

---

## 将来の拡張予定（MVP後）

- **アラート時間のユーザー設定**：`alert_rules` + `alert_logs` テーブルへ移行（設計済み・上記参照）
- 外出中ボタン・旅行モード
- iOS対応
- Web管理画面
- 緊急時の役割分担機能
