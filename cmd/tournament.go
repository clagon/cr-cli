package cmd

import (
	"fmt"
	"strconv"

	"github.com/clagon/cr-cli/internal/crtag"
	"github.com/clagon/crgo"
	"github.com/spf13/cobra"
)

var tournamentCmd = &cobra.Command{
	Use:   "tournament",
	Short: "大会に関する情報を取得・検索する",
}

var tournamentGetCmd = &cobra.Command{
	Use:   "get <TAG>",
	Short: "大会情報を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		tournament, err := c.GetTournament(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(tournament)
		}

		capStr := fmt.Sprintf("%d/%d", tournament.Capacity, tournament.MaxCapacity)

		pairs := [][2]string{
			{"NAME", tournament.Name},
			{"TAG", tournament.Tag},
			{"STATUS", string(tournament.Status)},
			{"TYPE", string(tournament.Type)},
			{"CAPACITY", capStr},
			{"LEVEL CAP", strconv.Itoa(tournament.LevelCap)},
			{"CREATED", tournament.CreatedTime},
		}

		return p.KeyValue(pairs)
	},
}

var tournamentSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "大会を名前で検索する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		name, err := cmd.Flags().GetString("name")
		if err != nil {
			return err
		}

		c, err := newClient()
		if err != nil {
			return err
		}

		pag, err := paginationFromFlags(cmd)
		if err != nil {
			return err
		}

		var crgoPag crgo.PaginationOptions
		if pag != nil {
			crgoPag = *pag
		}

		opts := &crgo.SearchTournamentsOptions{
			Name:       name,
			Pagination: crgoPag,
		}

		tournaments, err := c.SearchTournaments(ctx, opts)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(tournaments)
		}

		header := []string{"NAME", "TAG", "STATUS", "CAPACITY"}
		var rows [][]string
		for _, t := range tournaments.Items {
			capStr := fmt.Sprintf("%d/%d", t.Capacity, t.MaxCapacity)
			rows = append(rows, []string{
				t.Name,
				t.Tag,
				string(t.Status),
				capStr,
			})
		}

		return p.Table(header, rows)
	},
}

var tournamentGlobalListCmd = &cobra.Command{
	Use:   "global-list",
	Short: "グローバル大会の一覧を取得する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		tournaments, err := c.GetGlobalTournaments(ctx)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(tournaments)
		}

		header := []string{"NAME", "TAG"}
		var rows [][]string
		for _, t := range tournaments.Items {
			rows = append(rows, []string{
				t.Title,
				t.Tag,
			})
		}

		return p.Table(header, rows)
	},
}

var tournamentGlobalRankingCmd = &cobra.Command{
	Use:   "global-ranking <TAG>",
	Short: "グローバル大会のランキングを取得する",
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

		ranking, err := c.GetGlobalTournamentRanking(ctx, crtag.Normalize(args[0]), pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(ranking)
		}

		header := []string{"RANK", "NAME", "TAG"}
		var rows [][]string
		for _, r := range *ranking {
			rows = append(rows, []string{
				strconv.Itoa(r.Rank),
				r.Name,
				r.Tag,
			})
		}

		return p.Table(header, rows)
	},
}

func init() {
	rootCmd.AddCommand(tournamentCmd)

	tournamentCmd.AddCommand(tournamentGetCmd)

	addPaginationFlags(tournamentSearchCmd)
	tournamentSearchCmd.Flags().String("name", "", "大会名で検索")
	if err := tournamentSearchCmd.MarkFlagRequired("name"); err != nil {
		panic(err)
	}
	tournamentCmd.AddCommand(tournamentSearchCmd)

	tournamentCmd.AddCommand(tournamentGlobalListCmd)

	addPaginationFlags(tournamentGlobalRankingCmd)
	tournamentCmd.AddCommand(tournamentGlobalRankingCmd)
}
