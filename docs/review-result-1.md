# cr-cli 実装レビュー結果

レビュー日: 2026-07-12 / 対象ブランチ: `first-impl`

## 総評

プランへの追従度は非常に高く、コマンド体系・共通パターン(`RunE` + timeout + `newClient` + `wrapAPIError` + printer)・テスト構成はすべて仕様どおり実装されている。`go build` / `go vet` / `go test ./...` はすべて成功し、ヘルプ表示・トークン未設定エラー(終了コード1)も動作確認済み。crgo のモデル定義(`BattleList` がスライス型、`GameMode.Name` が string、`EloRating` の存在など)との整合もすべて確認した。

以下、**修正推奨1件、改善提案5件、軽微な指摘4件**。

---

## 🔴 修正推奨(実質的なバグ)

### 1. `leaderboard get` の TAG 列に ID が表示される

[cmd/leaderboard.go:86-94](cmd/leaderboard.go:86)

```go
header := []string{"RANK", "NAME", "TAG"}
...
rows = append(rows, []string{
    strconv.Itoa(i + 1),       // RANK: 単なる連番
    string(lb.Name),
    strconv.Itoa(lb.Id),       // ← TAG 列に Id を表示している
})
```

crgo の `GetLeaderboard` は `*model.LeaderboardList`(`Items []Leaderboard{Name, Id}`)を返すため、**Tag / Rank フィールドは存在しない**。現状はヘッダー `TAG` の下に数値 ID が表示され、ユーザーを誤解させる。

**修正案**: ヘッダーを実データに合わせて `RANK | NAME | ID` に変更する(RANK はページ内連番である旨を Long 説明に書くとなお良い)。

---

## 🟡 改善提案(動作はするが直す価値あり)

### 2. `printer.Printer` の `asJSON` フィールドが未使用(デッドコード)

[internal/printer/printer.go:12-23](internal/printer/printer.go:12)

`New(w, asJSON)` で受け取った `asJSON` はフィールドに保存されるだけで、どのメソッドからも参照されていない。JSON 分岐は各コマンドが `flagJSON` を直接見て行っている。

**修正案(どちらか)**:
- A. `asJSON` フィールドと `New` の第2引数を削除する(最小変更)
- B. `p.Print(v any, renderText func(*Printer) error) error` のような分岐メソッドを設け、各コマンドの `if flagJSON { return p.JSON(...) }` を一本化する

### 3. Ctrl+C でリクエストがキャンセルされない

[main.go:11](main.go:11) / [cmd/root.go:27-29](cmd/root.go:27)

`rootCmd.Execute()` を使っているため `cmd.Context()` は `context.Background()` 固定。30秒タイムアウトは効くが、SIGINT がコンテキストに伝播しない。

**修正案**: main で `ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt); defer stop()` を作り、`cmd.ExecuteContext(ctx)`(root.go に `ExecuteContext` を追加)を呼ぶ。

### 4. `MarkFlagRequired` の戻り値エラーが無視されている

[cmd/tournament.go:202](cmd/tournament.go:202)

```go
tournamentSearchCmd.MarkFlagRequired("name")  // error が捨てられている
```

フラグ名を打ち間違えた場合に無言で必須化が効かなくなる。`errcheck` 系リンターでも検出される。

**修正案**: `_ =` を明示するか、`cobra.CheckErr(...)` で包む。

### 5. `clan search` が条件なしで実行できてしまう

[cmd/clan.go:102-178](cmd/clan.go:102)

Clash Royale API の `/clans` 検索は最低1つのフィルタ条件が必須のため、フラグなしで実行すると API の 400 エラー(「リクエストが不正です」)になる。動作はするが、API を呼ぶ前に CLI 側で「検索条件を1つ以上指定してください(--name 等)」と返す方が親切。

**修正案**: `RunE` 冒頭で全検索フラグがゼロ値なら即エラーを返す。

### 6. `location get` / `ranking` 系の ID に数値バリデーションがない

[cmd/location.go:71](cmd/location.go:71) / [cmd/ranking.go:34](cmd/ranking.go:34) など

`leaderboard get` は `strconv.Atoi` で「IDは整数で指定してください」と検証している([cmd/leaderboard.go:61-64](cmd/leaderboard.go:61))のに対し、`location get` と `ranking` 各コマンドは文字列をそのまま API に渡すため、非数値を渡すと API エラー(404系)になる。挙動が不統一。

**修正案**: crgo の引数は string のままでよいので、CLI 側で `strconv.Atoi` による形式チェックだけ追加して統一する(`global` のような特殊 ID が必要なら許可リストで対応)。

---

## 🟢 軽微(お好みで)

### 7. `cards` コマンドの説明文が実態と不一致

[cmd/cards.go:13](cmd/cards.go:13) — 「カードに関する情報を取得・**操作**する」だが、read-only の CLI なので「取得する」が正確。

### 8. 30秒タイムアウト生成コードが全コマンドに重複

プラン指定どおりの実装だが、29コマンド全部に同じ3行があるので、`withTimeout(cmd) (context.Context, context.CancelFunc)` ヘルパーを root.go に置くと変更点が1箇所になる(タイムアウト値を変えたくなった時に効く)。

### 9. `--limit` に負数を渡した場合の検証がない

[cmd/root.go:92-119](cmd/root.go:92) — 負数はそのまま API に渡り 400 になる。`limit < 0` なら CLI 側でエラーにするとメッセージが分かりやすい。

### 10. テストのパス検証は `EscapedPath()` の方が厳密

[cmd/clan_test.go:38](cmd/clan_test.go:38) — `r.URL.Path` はデコード済みのため `/clans/#ABC123` で通るが、`r.URL.EscapedPath() != "/clans/%23ABC123"` を検証すると「タグが正しく URL エンコードされて送信される」ことまで保証できる。

---

## 確認済み・問題なし

- ✅ crgo 全29メソッドがコマンド化されている(プランの対応表と1:1で一致)
- ✅ `go build` / `go vet` / `go test ./...` すべて成功
- ✅ トークン解決の優先順位(`--token` > `CR_API_TOKEN`)、未設定時のエラーメッセージと終了コード1
- ✅ `crtag.Normalize` のタグ正規化と、warlog/riverrace 系の常時JSON出力(Long での明記も含む)
- ✅ `--after`/`--before` 同時指定エラー、ゼロ値時の `nil` パゲーション
- ✅ `wrapAPIError` のステータス別日本語メッセージ(テストで404系を検証済み)
- ✅ モデルフィールドの型整合(`GameMode.Name`=string、`JsonLocalizedName` の `string()` 変換、`EloRating`、`LadderTournamentRankingList`=スライス型 など)
- ✅ テストでの `clientFactory`/`clientOpts` 差し替えと復元、`httptest` + `WithBaseURL` 構成
- ✅ README のコマンド一覧・トークン取得手順・ページネーション説明が実装と一致

## 推奨対応順

1. #1(leaderboard get の列名) — 唯一の実質バグ
2. #2(printer の asJSON) — デッドコード除去
3. #3〜#6 — UX/堅牢性向上、まとめて対応可
4. #7〜#10 — 時間があれば