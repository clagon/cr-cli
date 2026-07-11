package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var leaderboardCmd = &cobra.Command{
	Use:   "leaderboard",
	Short: "リーダーボードに関する情報を取得する",
}

var leaderboardListCmd = &cobra.Command{
	Use:   "list",
	Short: "リーダーボードの一覧を取得する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		leaderboards, err := c.GetLeaderboards(ctx)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(leaderboards)
		}

		header := []string{"ID", "NAME"}
		var rows [][]string
		for _, lb := range leaderboards.Items {
			rows = append(rows, []string{
				strconv.Itoa(lb.Id),
				string(lb.Name),
			})
		}

		return p.Table(header, rows)
	},
}

var leaderboardGetCmd = &cobra.Command{
	Use:   "get <ID>",
	Short: "指定したリーダーボードのプレイヤー一覧を取得する",
	Long:  "指定したリーダーボードのプレイヤー一覧を取得します。RANK は現在のページにおけるデータの行番号（1開始の連番）を示します。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("IDは整数で指定してください: %w", err)
		}

		c, err := newClient()
		if err != nil {
			return err
		}

		pag, err := paginationFromFlags(cmd)
		if err != nil {
			return err
		}

		leaderboard, err := c.GetLeaderboard(ctx, id, pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(leaderboard)
		}

		header := []string{"RANK", "NAME", "ID"}
		var rows [][]string
		for i, lb := range leaderboard.Items {
			rows = append(rows, []string{
				strconv.Itoa(i + 1),
				string(lb.Name),
				strconv.Itoa(lb.Id),
			})
		}

		return p.Table(header, rows)
	},
}

func init() {
	rootCmd.AddCommand(leaderboardCmd)
	leaderboardCmd.AddCommand(leaderboardListCmd)

	addPaginationFlags(leaderboardGetCmd)
	leaderboardCmd.AddCommand(leaderboardGetCmd)
}
