package cmd

import (
	"errors"
	"strconv"

	"github.com/clagon/cr-cli/internal/crtag"
	"github.com/clagon/crgo"
	"github.com/spf13/cobra"
)

var clanCmd = &cobra.Command{
	Use:   "clan",
	Short: "クランに関する情報を取得・検索する",
}

var clanGetCmd = &cobra.Command{
	Use:   "get <TAG>",
	Short: "クラン情報を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		clan, err := c.GetClan(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(clan)
		}

		pairs := [][2]string{
			{"NAME", clan.Name},
			{"TAG", clan.Tag},
			{"TYPE", string(clan.Type)},
			{"SCORE", strconv.Itoa(clan.ClanScore)},
			{"WAR TROPHIES", strconv.Itoa(clan.ClanWarTrophies)},
			{"MEMBERS", strconv.Itoa(clan.Members)},
			{"REQUIRED TROPHIES", strconv.Itoa(clan.RequiredTrophies)},
			{"LOCATION", clan.Location.Name},
			{"DESCRIPTION", clan.Description},
		}

		return p.KeyValue(pairs)
	},
}

var clanMembersCmd = &cobra.Command{
	Use:   "members <TAG>",
	Short: "クランメンバーの一覧を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		pag, err := paginationFromFlags(cmd)
		if err != nil {
			return err
		}

		members, err := c.GetClanMembers(ctx, crtag.Normalize(args[0]), pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(members)
		}

		header := []string{"RANK", "NAME", "TAG", "ROLE", "TROPHIES", "DONATIONS"}
		var rows [][]string
		for _, m := range members.Items {
			rows = append(rows, []string{
				strconv.Itoa(m.ClanRank),
				m.Name,
				m.Tag,
				string(m.Role),
				strconv.Itoa(m.Trophies),
				strconv.Itoa(m.Donations),
			})
		}

		return p.Table(header, rows)
	},
}

var clanSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "クランを検索する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		pag, err := paginationFromFlags(cmd)
		if err != nil {
			return err
		}

		name, err := cmd.Flags().GetString("name")
		if err != nil {
			return err
		}
		locID, err := cmd.Flags().GetInt("location-id")
		if err != nil {
			return err
		}
		minMem, err := cmd.Flags().GetInt("min-members")
		if err != nil {
			return err
		}
		maxMem, err := cmd.Flags().GetInt("max-members")
		if err != nil {
			return err
		}
		minScore, err := cmd.Flags().GetInt("min-score")
		if err != nil {
			return err
		}

		if name == "" && locID == 0 && minMem == 0 && maxMem == 0 && minScore == 0 {
			return errors.New("検索条件を1つ以上指定してください（--name, --location-id, --min-members, --max-members, --min-score のいずれか）")
		}

		var crgoPag crgo.PaginationOptions
		if pag != nil {
			crgoPag = *pag
		}

		searchOpts := &crgo.SearchClansOptions{
			Name:       name,
			LocationId: locID,
			MinMembers: minMem,
			MaxMembers: maxMem,
			MinScore:   minScore,
			Pagination: crgoPag,
		}

		clans, err := c.SearchClans(ctx, searchOpts)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(clans)
		}

		header := []string{"NAME", "TAG", "MEMBERS", "SCORE", "LOCATION"}
		var rows [][]string
		for _, clan := range clans.Items {
			rows = append(rows, []string{
				clan.Name,
				clan.Tag,
				strconv.Itoa(clan.Members),
				strconv.Itoa(clan.ClanScore),
				clan.Location.Name,
			})
		}

		return p.Table(header, rows)
	},
}

var clanWarlogCmd = &cobra.Command{
	Use:   "warlog <TAG>",
	Short: "クランの大戦ログを取得する",
	Long:  "このコマンドは、レスポンス構造が深いため常にJSON形式で結果を出力します。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		pag, err := paginationFromFlags(cmd)
		if err != nil {
			return err
		}

		warlog, err := c.GetClanWarLog(ctx, crtag.Normalize(args[0]), pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		return p.JSON(warlog)
	},
}

var clanCurrentWarCmd = &cobra.Command{
	Use:   "current-war <TAG>",
	Short: "クランの現在の大戦情報を取得する",
	Long:  "このコマンドは、レスポンス構造が深いため常にJSON形式で結果を出力します。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		war, err := c.GetCurrentWar(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		return p.JSON(war)
	},
}

var clanRiverraceCmd = &cobra.Command{
	Use:   "riverrace <TAG>",
	Short: "クランの現在のリバーレース情報を取得する",
	Long:  "このコマンドは、レスポンス構造が深いため常にJSON形式で結果を出力します。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		race, err := c.GetCurrentRiverRace(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		return p.JSON(race)
	},
}

var clanRiverraceLogCmd = &cobra.Command{
	Use:   "riverrace-log <TAG>",
	Short: "クランのリバーレースログを取得する",
	Long:  "このコマンドは、レスポンス構造が深いため常にJSON形式で結果を出力します。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		pag, err := paginationFromFlags(cmd)
		if err != nil {
			return err
		}

		log, err := c.GetRiverRaceLog(ctx, crtag.Normalize(args[0]), pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		return p.JSON(log)
	},
}

func init() {
	rootCmd.AddCommand(clanCmd)

	addPaginationFlags(clanMembersCmd)
	addPaginationFlags(clanSearchCmd)
	addPaginationFlags(clanWarlogCmd)
	addPaginationFlags(clanRiverraceLogCmd)

	clanSearchCmd.Flags().String("name", "", "クラン名で検索")
	clanSearchCmd.Flags().Int("location-id", 0, "ロケーションIDでフィルタ")
	clanSearchCmd.Flags().Int("min-members", 0, "最小メンバー数")
	clanSearchCmd.Flags().Int("max-members", 0, "最大メンバー数")
	clanSearchCmd.Flags().Int("min-score", 0, "最小クランスコア")

	clanCmd.AddCommand(clanGetCmd)
	clanCmd.AddCommand(clanMembersCmd)
	clanCmd.AddCommand(clanSearchCmd)
	clanCmd.AddCommand(clanWarlogCmd)
	clanCmd.AddCommand(clanCurrentWarCmd)
	clanCmd.AddCommand(clanRiverraceCmd)
	clanCmd.AddCommand(clanRiverraceLogCmd)
}
