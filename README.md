# cr-cli

`cr-cli` は Clash Royale API の Go 用型付きクライアントライブラリ `github.com/clagon/crgo` をラップしたコマンドラインインターフェース（CLI）ツールです。

## インストール

Go がインストールされている環境で、以下のコマンドを実行してインストールします：

```bash
go install github.com/clagon/cr-cli@latest
```

## APIトークンの取得と設定

Clash Royale API を利用するには、開発者ポータルで API キー（トークン）を発行する必要があります。

1. [Clash Royale Developer Portal](https://developer.clashroyale.com/) にアクセスし、アカウントを作成またはログインします。
2. マイキー（My Keys）ページへ移動し、**Create New Key** をクリックします。
3. キーの名前、説明、および **APIキーを使用する環境のグローバルIPアドレス** を入力してキーを作成します。
4. 生成されたトークン（非常に長い文字列）をコピーします。

### トークンの設定方法

`cr-cli` は以下のいずれかの方法でトークンを受け取ります（優先順位：`--token` フラグ ＞ 環境変数 `CR_API_TOKEN`）。

#### 1. 環境変数による指定（推奨）

```bash
export CR_API_TOKEN="あなたのAPIトークン"
```

#### 2. コマンドラインフラグによる指定

```bash
cr-cli player get "#TAG" --token "あなたのAPIトークン"
```

---

## グローバルオプション

すべてのコマンドで利用可能な共通フラグです。

- `--token string` : APIトークンを指定します（指定がない場合は環境変数 `CR_API_TOKEN` から読み込みます）。
- `--json` : 生JSONレスポンスをそのまま出力します（インデント2スペースでフォーマットされます）。

---

## ページネーション

`[P]` マークが付いている一覧取得系のコマンドでは、以下のページネーション用フラグが使用可能です。

- `--limit int` : 取得するデータの最大件数を制限します。
- `--after string` : 指定したカーソルより後ろのデータを取得します。
- `--before string` : 指定したカーソルより前のデータを取得します。

> [!WARNING]
> `--after` と `--before` を同時に指定することはできません。

---

## コマンド一覧と実行例

### プレイヤー情報 (player)

- **詳細取得**
  ```bash
  cr-cli player get "<PLAYER_TAG>"
  ```
  *例：* `cr-cli player get "#ABC123XYZ"`
- **今後の獲得予定宝箱一覧**
  ```bash
  cr-cli player chests "<PLAYER_TAG>"
  ```
- **バトル履歴**
  ```bash
  cr-cli player battles "<PLAYER_TAG>"
  ```

### クラン情報 (clan)

- **詳細取得**
  ```bash
  cr-cli clan get "<CLAN_TAG>"
  ```
- **メンバー一覧** `[P]`
  ```bash
  cr-cli clan members "<CLAN_TAG>" --limit 10
  ```
- **クラン検索** `[P]`
  ```bash
  cr-cli clan search --name "クラン名" --min-members 10 --max-members 50
  ```
- **対戦ログ（JSON出力のみ）** `[P]`
  ```bash
  cr-cli clan warlog "<CLAN_TAG>"
  ```
- **現在の大戦状況（JSON出力のみ）**
  ```bash
  cr-cli clan current-war "<CLAN_TAG>"
  ```
- **現在のリバーレース状況（JSON出力のみ）**
  ```bash
  cr-cli clan riverrace "<CLAN_TAG>"
  ```
- **リバーレースログ（JSON出力のみ）** `[P]`
  ```bash
  cr-cli clan riverrace-log "<CLAN_TAG>"
  ```

### カード情報 (cards)

- **全カードの一覧取得** `[P]`
  ```bash
  cr-cli cards list --limit 20
  ```

### 大会情報 (tournament)

- **詳細取得**
  ```bash
  cr-cli tournament get "<TOURNAMENT_TAG>"
  ```
- **大会検索** `[P]`
  ```bash
  cr-cli tournament search --name "大会名"
  ```
- **グローバル大会一覧**
  ```bash
  cr-cli tournament global-list
  ```
- **グローバル大会ランキング** `[P]`
  ```bash
  cr-cli tournament global-ranking "<TOURNAMENT_TAG>"
  ```

### ロケーション情報 (location)

- **ロケーション一覧取得** `[P]`
  ```bash
  cr-cli location list
  ```
- **ロケーション詳細**
  ```bash
  cr-cli location get "<LOCATION_ID>"
  ```

### 各種ランキング (ranking)

- **クランランキング** `[P]`
  ```bash
  cr-cli ranking clans "<LOCATION_ID>"
  ```
- **プレイヤーランキング** `[P]`
  ```bash
  cr-cli ranking players "<LOCATION_ID>"
  ```
- **クラン対戦ランキング** `[P]`
  ```bash
  cr-cli ranking clan-wars "<LOCATION_ID>"
  ```
- **伝説の道（PathOfLegend）ランキング** `[P]`
  ```bash
  cr-cli ranking path-of-legend "<LOCATION_ID>"
  ```

### シーズン情報 (season)

- **過去シーズン一覧（通常）**
  ```bash
  cr-cli season list
  ```
- **過去シーズン一覧（V2）**
  ```bash
  cr-cli season list-v2
  ```
- **シーズン詳細**
  ```bash
  cr-cli season get "<SEASON_ID>"
  ```
- **シーズンのプレイヤーランキング** `[P]`
  ```bash
  cr-cli season rankings "<SEASON_ID>"
  ```
- **シーズンの伝説の道ランキング** `[P]`
  ```bash
  cr-cli season pol-rankings "<SEASON_ID>"
  ```

### リーダーボード (leaderboard)

- **リーダーボード一覧取得**
  ```bash
  cr-cli leaderboard list
  ```
- **特定リーダーボードのプレイヤー一覧** `[P]`
  ```bash
  cr-cli leaderboard get <LEADERBOARD_ID>
  ```

### イベント情報 (event)

- **イベント一覧取得**
  ```bash
  cr-cli event list
  ```

---

## 開発とテスト

テストを実行するには以下のコマンドを使用します：

```bash
go test ./...
```