package cmd

import (
	"strconv"

	"github.com/spf13/cobra"
)

var seasonCmd = &cobra.Command{
	Use:   "season",
	Short: "シーズンに関する情報を取得する",
}

var seasonListCmd = &cobra.Command{
	Use:   "list",
	Short: "シーズンの一覧を取得する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		seasons, err := c.ListTopPlayerLeagueSeasons(ctx)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(seasons)
		}

		header := []string{"ID"}
		var rows [][]string
		for _, s := range seasons.Items {
			rows = append(rows, []string{
				s.Id,
			})
		}

		return p.Table(header, rows)
	},
}

var seasonListV2Cmd = &cobra.Command{
	Use:   "list-v2",
	Short: "シーズンの一覧を取得する（V2）",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		seasons, err := c.ListTopPlayerLeagueSeasonsV2(ctx)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(seasons)
		}

		header := []string{"ID"}
		var rows [][]string
		for _, s := range seasons.Items {
			rows = append(rows, []string{
				s.Id,
			})
		}

		return p.Table(header, rows)
	},
}

var seasonGetCmd = &cobra.Command{
	Use:   "get <SEASON_ID>",
	Short: "シーズン詳細を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		season, err := c.GetTopPlayerLeagueSeason(ctx, args[0])
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(season)
		}

		pairs := [][2]string{
			{"ID", season.Id},
		}

		return p.KeyValue(pairs)
	},
}

var seasonRankingsCmd = &cobra.Command{
	Use:   "rankings <SEASON_ID>",
	Short: "シーズンのプレイヤーランキングを取得する",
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

		rankings, err := c.GetTopPlayerLeagueSeasonRankings(ctx, args[0], pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(rankings)
		}

		header := []string{"RANK", "NAME", "TAG", "TROPHIES", "CLAN"}
		var rows [][]string
		for _, item := range rankings.Items {
			rows = append(rows, []string{
				strconv.Itoa(item.Rank),
				item.Name,
				item.Tag,
				strconv.Itoa(item.Trophies),
				item.Clan.Name,
			})
		}

		return p.Table(header, rows)
	},
}

var seasonPolRankingsCmd = &cobra.Command{
	Use:   "pol-rankings <SEASON_ID>",
	Short: "シーズンの伝説の道ランキングを取得する",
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

		rankings, err := c.GetTopPlayerPathOfLegendSeasonRankings(ctx, args[0], pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(rankings)
		}

		header := []string{"RANK", "NAME", "TAG", "ELO"}
		var rows [][]string
		for _, item := range rankings.Items {
			rows = append(rows, []string{
				strconv.Itoa(item.Rank),
				item.Name,
				item.Tag,
				strconv.Itoa(item.EloRating),
			})
		}

		return p.Table(header, rows)
	},
}

func init() {
	rootCmd.AddCommand(seasonCmd)

	seasonCmd.AddCommand(seasonListCmd)
	seasonCmd.AddCommand(seasonListV2Cmd)
	seasonCmd.AddCommand(seasonGetCmd)

	addPaginationFlags(seasonRankingsCmd)
	seasonCmd.AddCommand(seasonRankingsCmd)

	addPaginationFlags(seasonPolRankingsCmd)
	seasonCmd.AddCommand(seasonPolRankingsCmd)
}
