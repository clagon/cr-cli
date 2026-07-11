# cr-cli: crgo を使った Clash Royale API ラッパー CLI 実装プラン

## Context(背景と目的)

- このリポジトリ(`github.com/clagon/cr-cli`)は現在ほぼ空(`go.mod` / `go.sum` / `README.md` のみ)の新規プロジェクト。
- 自作ライブラリ `github.com/clagon/crgo`(Clash Royale API の型付きクライアント、全29メソッド)をラップする CLI アプリケーションを新規作成する。
- **このプランは初学者・新規参画者が読んで実装することを想定し、誰が実装しても同じ成果物になるよう、コマンド名・フラグ名・出力カラム・エラーメッセージ・終了コードまで固定で指定する。** 迷ったらこのプランの記載に従うこと。

### ユーザー決定事項

| 項目 | 決定 |
|---|---|
| CLIフレームワーク | `spf13/cobra` |
| コマンド範囲 | crgo の**全エンドポイント**(29メソッド) |
| 出力形式 | 人間向けテキスト/テーブル(デフォルト)+ `--json` フラグで生JSON |
| トークン | 環境変数 `CR_API_TOKEN` + `--token` フラグで上書き |

### crgo ライブラリの要点(調査済み・実装時に再調査不要)

- クライアント生成: `crgo.NewClient(token string, opts ...crgo.ClientOption) (*crgo.Client, error)`。トークンが空文字だとエラーを返す。
- 全メソッドが第1引数に `context.Context` を取る。
- タグ(`#ABC123` 形式)はライブラリ側で `url.PathEscape` される(`escapedPath`)ので、**CLI からは `#` 付きの生タグをそのまま渡してよい**。
- ページネーション: `crgo.PaginationOptions{Limit int, After string, Before string}`(After と Before は同時指定不可)。各メソッドは `*PaginationOptions` を受け取り `nil` 可。
- 検索: `crgo.SearchClansOptions{Name string, LocationId int, MinMembers int, MaxMembers int, MinScore int, Pagination PaginationOptions}` / `crgo.SearchTournamentsOptions{Name string, Pagination PaginationOptions}`
- エラー: 非2xxは `*crgo.APIError`(フィールド: `StatusCode int`, `Reason`, `Message`, `Type string`)。`errors.As` で取り出せる。
- テスト用: `crgo.WithBaseURL(rawURL)` でベースURLを差し替え可能(httptest サーバーを指せる)。
- `model.JsonLocalizedName` は `type JsonLocalizedName string`(単なる string。表示時は `string(v)` で変換)。

---

## 成果物の全体像

### コマンドツリー(crgo メソッドとの対応。この表が仕様の中心)

グローバルフラグ(root に PersistentFlags で定義):
- `--token string` … APIトークン(未指定時は環境変数 `CR_API_TOKEN`)
- `--json` … 生JSONを出力(インデント2スペースの `json.MarshalIndent`)

`[P]` = ページネーションフラグ `--limit int` / `--after string` / `--before string` を持つコマンド。

| コマンド | 引数 | crgo メソッド |
|---|---|---|
| `cr-cli player get <TAG>` | プレイヤータグ | `GetPlayer` |
| `cr-cli player chests <TAG>` | プレイヤータグ | `GetPlayerUpcomingChests` |
| `cr-cli player battles <TAG>` | プレイヤータグ | `GetPlayerBattles` |
| `cr-cli clan get <TAG>` | クランタグ | `GetClan` |
| `cr-cli clan members <TAG>` [P] | クランタグ | `GetClanMembers` |
| `cr-cli clan search` [P] + 検索フラグ | なし | `SearchClans` |
| `cr-cli clan warlog <TAG>` [P] | クランタグ | `GetClanWarLog` |
| `cr-cli clan current-war <TAG>` | クランタグ | `GetCurrentWar` |
| `cr-cli clan riverrace <TAG>` | クランタグ | `GetCurrentRiverRace` |
| `cr-cli clan riverrace-log <TAG>` [P] | クランタグ | `GetRiverRaceLog` |
| `cr-cli cards list` [P] | なし | `GetCards` |
| `cr-cli tournament get <TAG>` | 大会タグ | `GetTournament` |
| `cr-cli tournament search` [P] + `--name` | なし | `SearchTournaments` |
| `cr-cli tournament global-list` | なし | `GetGlobalTournaments` |
| `cr-cli tournament global-ranking <TAG>` [P] | 大会タグ | `GetGlobalTournamentRanking` |
| `cr-cli location list` [P] | なし | `GetLocations` |
| `cr-cli location get <ID>` | ロケーションID | `GetLocation` |
| `cr-cli ranking clans <LOCATION_ID>` [P] | ロケーションID | `GetClanRanking` |
| `cr-cli ranking players <LOCATION_ID>` [P] | ロケーションID | `GetPlayerRanking` |
| `cr-cli ranking clan-wars <LOCATION_ID>` [P] | ロケーションID | `GetClanWarsRanking` |
| `cr-cli ranking path-of-legend <LOCATION_ID>` [P] | ロケーションID | `GetPlayerPathOfLegendRanking` |
| `cr-cli season list` | なし | `ListTopPlayerLeagueSeasons` |
| `cr-cli season list-v2` | なし | `ListTopPlayerLeagueSeasonsV2` |
| `cr-cli season get <SEASON_ID>` | シーズンID | `GetTopPlayerLeagueSeason` |
| `cr-cli season rankings <SEASON_ID>` [P] | シーズンID | `GetTopPlayerLeagueSeasonRankings` |
| `cr-cli season pol-rankings <SEASON_ID>` [P] | シーズンID | `GetTopPlayerPathOfLegendSeasonRankings` |
| `cr-cli leaderboard list` | なし | `GetLeaderboards` |
| `cr-cli leaderboard get <ID>` [P] | リーダーボードID(int) | `GetLeaderboard` |
| `cr-cli event list` | なし | `GetTrailEvents` |

`clan search` の検索フラグ: `--name string` / `--location-id int` / `--min-members int` / `--max-members int` / `--min-score int`(いずれもゼロ値なら未指定として構造体にそのまま渡す)。

### ディレクトリ構成

```
cr-cli/
├── main.go                  // cmd.Execute() を呼ぶだけ
├── go.mod / go.sum
├── cmd/
│   ├── root.go              // rootCmd, グローバルフラグ, クライアント生成, 共通ヘルパー
│   ├── player.go
│   ├── clan.go
│   ├── cards.go
│   ├── tournament.go
│   ├── location.go
│   ├── ranking.go
│   ├── season.go
│   ├── leaderboard.go
│   ├── event.go
│   └── clan_test.go         // httptest を使ったコマンドレベルのテスト(代表1ファイル)
├── internal/
│   ├── printer/
│   │   ├── printer.go       // JSON出力 / tabwriterテーブル / key-value表示
│   │   └── printer_test.go
│   └── crtag/
│       ├── crtag.go         // タグ正規化 Normalize()
│       └── crtag_test.go
└── README.md                // 使い方(全コマンド一覧・トークン取得方法)
```

---

## 共通仕様(全コマンドに適用。ここが同一成果物の鍵)

### 1. トークン解決(cmd/root.go)

```go
// 優先順位: --token フラグ > 環境変数 CR_API_TOKEN
func resolveToken() (string, error) {
    if flagToken != "" { return flagToken, nil }
    if v := os.Getenv("CR_API_TOKEN"); v != "" { return v, nil }
    return "", errors.New("APIトークンが指定されていません。--token フラグか環境変数 CR_API_TOKEN を設定してください")
}
```

クライアント生成ヘルパー `newClient() (*crgo.Client, error)` を root.go に置き、各コマンドの `RunE` 冒頭で呼ぶ。

### 2. タグ正規化(internal/crtag)

```go
// Normalize はユーザー入力のタグを API 形式に整える。
// 例: "abc123" → "#ABC123", " #abc123 " → "#ABC123"
func Normalize(tag string) string {
    t := strings.ToUpper(strings.TrimSpace(tag))
    if t == "" { return t }
    if !strings.HasPrefix(t, "#") { t = "#" + t }
    return t
}
```

タグを引数に取る全コマンドで、crgo に渡す前に必ず `crtag.Normalize` を通す。

### 3. 出力(internal/printer)

`printer.Printer` 構造体を作る: `New(w io.Writer, asJSON bool) *Printer`。メソッドは3つだけ:

- `JSON(v any) error` … `json.MarshalIndent(v, "", "  ")` + 改行
- `KeyValue(pairs [][2]string)` … 詳細系(player get / clan get 等)。`text/tabwriter` で `キー:\t値` を出力
- `Table(header []string, rows [][]string)` … 一覧系。`text/tabwriter`(`minwidth=0, tabwidth=8, padding=2, padchar=' '`)でヘッダー行+データ行を出力。0件のときは `該当するデータがありません` とだけ出力

各コマンドは「`--json` なら `p.JSON(result)` を呼んで終了、そうでなければ整形表示」という同一パターンで書く。

### 4. テーブル/詳細表示のカラム定義(固定)

**詳細系(KeyValue)** — 表示するキーと元フィールド:

- `player get`: NAME, TAG, LEVEL(ExpLevel), TROPHIES, BEST TROPHIES, WINS, LOSSES, BATTLE COUNT, CLAN(`Clan.Name (Clan.Tag)`、無所属なら `-`), ARENA(`string(Arena.Name)`)
- `clan get`: NAME, TAG, TYPE, SCORE(ClanScore), WAR TROPHIES(ClanWarTrophies), MEMBERS(`Members`), REQUIRED TROPHIES, LOCATION(`Location.Name`), DESCRIPTION
- `tournament get`: NAME, TAG, STATUS, TYPE, CAPACITY(`Capacity/MaxCapacity` 形式), LEVEL CAP, CREATED(CreatedTime)
- `location get`: ID, NAME, COUNTRY(`IsCountry` が true なら CountryCode、false なら `-`)
- `season get`: ID のみ

**一覧系(Table)** — ヘッダーと元フィールド:

- `player chests`: `INDEX | NAME`(Items から。NAME は `string(Chest.Name)`)
- `player battles`: `TIME | TYPE | GAME MODE | RESULT`(Items ではなく BattleList はスライス。RESULT は `Team[0].Crowns` と `Opponent[0].Crowns` を比較し `WIN`/`LOSS`/`DRAW`、さらに `3-1` のようにクラウン数を併記: `WIN (3-1)`。Team/Opponent が空なら `-`)
- `clan members`: `RANK | NAME | TAG | ROLE | TROPHIES | DONATIONS`(ClanRank, Name, Tag, Role, Trophies, Donations)
- `clan search`: `NAME | TAG | MEMBERS | SCORE | LOCATION`(Location.Name)
- `clan warlog` / `clan riverrace-log` / `clan current-war` / `clan riverrace`: 構造が深いため**テーブル化せず、`--json` と同じJSON整形出力とする**(printer.JSON を常に使用)。ヘルプの Long にその旨を明記
- `cards list`: `ID | NAME | RARITY | ELIXIR | MAX LEVEL`(Items.Items。NAME は `string(Item.Name)`。SupportItems は表示しない)
- `tournament search` / `tournament global-list`: `NAME | TAG | STATUS | CAPACITY`(global-list は LadderTournament のため NAME/TAG のほか表示できるものだけ。実装時に構造体を見て NAME | TAG | STATUS が無ければ NAME | TAG のみ)
- `tournament global-ranking`: `RANK | NAME | TAG`
- `location list`: `ID | NAME | COUNTRY CODE`
- `ranking players` / `season rankings`: `RANK | NAME | TAG | TROPHIES | CLAN`(Clan.Name)
- `ranking clans` / `ranking clan-wars`: `RANK | NAME | TAG | SCORE | MEMBERS`(ClanScore)
- `ranking path-of-legend` / `season pol-rankings`: `RANK | NAME | TAG`(+ 構造体に EloRating 等があれば追加してよいが、無ければこの3列)
- `season list` / `season list-v2`: `ID`
- `leaderboard list`: `ID | NAME`(`string(Leaderboard.Name)`)
- `leaderboard get`: `RANK | NAME | TAG`(LeaderboardList の Items 構造に合わせる)
- `event list`: `EVENT TAG | TITLE`(`string(TrailEvent.Title)`)

### 5. ページネーションフラグ(cmd/root.go にヘルパー)

```go
func addPaginationFlags(cmd *cobra.Command) { /* --limit, --after, --before を登録 */ }
func paginationFromFlags(cmd *cobra.Command) (*crgo.PaginationOptions, error) {
    // 全てゼロ値なら nil を返す。after と before 両方指定ならエラー:
    // "--after と --before は同時に指定できません"
}
```

### 6. エラーハンドリングと終了コード

- 全コマンドは `RunE` を使う(`Run` は使わない)。
- root に `SilenceUsage: true`, `SilenceErrors: true` を設定。
- `main.go`:

```go
func main() {
    if err := cmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, "エラー:", err)
        os.Exit(1)
    }
}
```

- root.go に APIError 変換ヘルパーを置き、各 RunE で crgo 呼び出しのエラーを包む:

```go
func wrapAPIError(err error) error {
    var apiErr *crgo.APIError
    if errors.As(err, &apiErr) {
        switch apiErr.StatusCode {
        case 400: return fmt.Errorf("リクエストが不正です: %w", err)
        case 403: return fmt.Errorf("認証に失敗しました。トークンと許可IPアドレスを確認してください: %w", err)
        case 404: return fmt.Errorf("指定されたリソースが見つかりません: %w", err)
        case 429: return fmt.Errorf("リクエスト制限に達しました。しばらく待って再実行してください: %w", err)
        case 503: return fmt.Errorf("APIがメンテナンス中です: %w", err)
        default:  return fmt.Errorf("APIエラーが発生しました: %w", err)
        }
    }
    return err
}
```

- 終了コード: 成功 `0` / 失敗(引数エラー・APIエラーとも)`1` のみ。

### 7. context

各 `RunE` の冒頭で `ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)` を作り `defer cancel()`。

### 8. コマンド定義の統一パターン(全コマンドこの形で書く)

```go
var playerGetCmd = &cobra.Command{
    Use:   "get <TAG>",
    Short: "プレイヤー情報を取得する",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
        defer cancel()
        c, err := newClient()
        if err != nil { return err }
        player, err := c.GetPlayer(ctx, crtag.Normalize(args[0]))
        if err != nil { return wrapAPIError(err) }
        p := newPrinter(cmd) // root.go のヘルパー。--json を見て printer.New(cmd.OutOrStdout(), flagJSON)
        if flagJSON { return p.JSON(player) }
        p.KeyValue(...)
        return nil
    },
}
```

親コマンド(`player`, `clan` など)は `RunE` を持たず `Short` 説明のみ。サブコマンド未指定時は cobra が自動でヘルプを表示する。

---

## 実装ステップ(この順に進める)

1. **依存追加とスキャフォールド**
   - `go get github.com/spf13/cobra@latest`(go.mod の crgo 行から `// indirect` が外れることも確認)
   - `main.go`、`cmd/root.go` を作成。`cr-cli --help` が出るところまで。
   - rootCmd: `Use: "cr-cli"`, `Short: "Clash Royale API を操作するCLIツール"`, グローバルフラグ `--token` / `--json`、`SilenceUsage/SilenceErrors`、`resolveToken` / `newClient` / `wrapAPIError` / `addPaginationFlags` / `paginationFromFlags` を実装。
2. **internal/crtag** — `Normalize` + テーブル駆動テスト(`"abc" → "#ABC"`, `"#abc" → "#ABC"`, `" #A1 " → "#A1"`, `"" → ""`)。
3. **internal/printer** — `JSON` / `KeyValue` / `Table` + テスト(`bytes.Buffer` に書いて期待文字列と比較。0件時メッセージも)。
4. **cmd/player.go** — 3コマンド。ここで「§8 統一パターン」を確立し、以降は同じ形を繰り返す。
5. **cmd/clan.go** — 7コマンド(warlog / riverrace 系はJSON固定出力)。
6. **cmd/cards.go, cmd/event.go, cmd/leaderboard.go** — 単純な一覧系。
7. **cmd/tournament.go, cmd/location.go, cmd/ranking.go, cmd/season.go** — 残り全部。
8. **コマンドテスト(cmd/clan_test.go)** — `httptest.NewServer` で固定JSONを返すモックを立て、`crgo.WithBaseURL(server.URL)` を使えるようにする。そのために `newClient` はテストから差し替え可能にする(パッケージ変数 `var clientFactory = defaultClientFactory` 方式)。`clan get` の正常系(テーブル出力の文字列比較)と 404 エラー系(エラーメッセージに「見つかりません」を含む)の2ケース。
9. **README.md** — インストール(`go install`)、トークン取得手順(developer.clashroyale.com で IP を登録してキー作成)、環境変数設定、全コマンド一覧と実行例(`cr-cli player get "#TAG" --json` 等)。

## 検証(実装完了の判定基準)

1. `go build ./...` / `go vet ./...` / `go test ./...` がすべて成功する。
2. `go run . --help` で全サブコマンド(player/clan/cards/tournament/location/ranking/season/leaderboard/event)が表示される。
3. トークン未設定で `go run . cards list` を実行すると、stderr に「APIトークンが指定されていません…」が出て終了コード 1。
4. (実トークンがある場合)`CR_API_TOKEN=xxx go run . cards list --limit 5` でカード5件のテーブルが表示され、`--json` 付きで生JSONが出る。タグ系は `CR_API_TOKEN=xxx go run . player get <実在タグ>` で確認。
5. 存在しないタグ(例: `#00000000`)で「指定されたリソースが見つかりません」+終了コード 1。

## 実装しないこと(スコープ外)

- 設定ファイル(~/.config)対応、シェル補完、キャッシュ、リトライ、ページネーションの自動追従(after カーソルの自動巡回)
- crgo 側の変更(CLI リポジトリのみ変更する)