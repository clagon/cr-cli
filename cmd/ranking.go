package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var rankingCmd = &cobra.Command{
	Use:   "ranking",
	Short: "各種ランキング情報を取得する",
}

func validateLocationID(idStr string) error {
	if idStr != "global" {
		if _, err := strconv.Atoi(idStr); err != nil {
			return fmt.Errorf("ロケーションIDは整数または 'global' で指定してください: %w", err)
		}
	}
	return nil
}

var rankingClansCmd = &cobra.Command{
	Use:   "clans <LOCATION_ID>",
	Short: "クランランキングを取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		if err := validateLocationID(args[0]); err != nil {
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

		rankings, err := c.GetClanRanking(ctx, args[0], pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(rankings)
		}

		header := []string{"RANK", "NAME", "TAG", "SCORE", "MEMBERS"}
		var rows [][]string
		for _, item := range rankings.Items {
			rows = append(rows, []string{
				strconv.Itoa(item.Rank),
				item.Name,
				item.Tag,
				strconv.Itoa(item.ClanScore),
				strconv.Itoa(item.Members),
			})
		}

		return p.Table(header, rows)
	},
}

var rankingPlayersCmd = &cobra.Command{
	Use:   "players <LOCATION_ID>",
	Short: "プレイヤーランキングを取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		if err := validateLocationID(args[0]); err != nil {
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

		rankings, err := c.GetPlayerRanking(ctx, args[0], pag)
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

var rankingClanWarsCmd = &cobra.Command{
	Use:   "clan-wars <LOCATION_ID>",
	Short: "クラン対戦ランキングを取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		if err := validateLocationID(args[0]); err != nil {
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

		rankings, err := c.GetClanWarsRanking(ctx, args[0], pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(rankings)
		}

		header := []string{"RANK", "NAME", "TAG", "SCORE", "MEMBERS"}
		var rows [][]string
		for _, item := range rankings.Items {
			rows = append(rows, []string{
				strconv.Itoa(item.Rank),
				item.Name,
				item.Tag,
				strconv.Itoa(item.ClanScore),
				strconv.Itoa(item.Members),
			})
		}

		return p.Table(header, rows)
	},
}

var rankingPathOfLegendCmd = &cobra.Command{
	Use:   "path-of-legend <LOCATION_ID>",
	Short: "伝説の道ランキングを取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		if err := validateLocationID(args[0]); err != nil {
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

		rankings, err := c.GetPlayerPathOfLegendRanking(ctx, args[0], pag)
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
	rootCmd.AddCommand(rankingCmd)

	addPaginationFlags(rankingClansCmd)
	rankingCmd.AddCommand(rankingClansCmd)

	addPaginationFlags(rankingPlayersCmd)
	rankingCmd.AddCommand(rankingPlayersCmd)

	addPaginationFlags(rankingClanWarsCmd)
	rankingCmd.AddCommand(rankingClanWarsCmd)

	addPaginationFlags(rankingPathOfLegendCmd)
	rankingCmd.AddCommand(rankingPathOfLegendCmd)
}
