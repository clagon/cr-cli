package cmd

import (
	"strconv"

	"github.com/spf13/cobra"
)

var cardsCmd = &cobra.Command{
	Use:   "cards",
	Short: "カードに関する情報を取得する",
}

var cardsListCmd = &cobra.Command{
	Use:   "list",
	Short: "全カードの一覧を取得する",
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

		cards, err := c.GetCards(ctx, pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(cards)
		}

		header := []string{"ID", "NAME", "RARITY", "ELIXIR", "MAX LEVEL"}
		var rows [][]string
		for _, item := range cards.Items {
			// エリクサーコスト可変カード(ミラー等)は nil のため "-" で表示
			elixir := "-"
			if item.ElixirCost != nil {
				elixir = strconv.Itoa(*item.ElixirCost)
			}
			rows = append(rows, []string{
				strconv.Itoa(item.Id),
				string(item.Name),
				string(item.Rarity),
				elixir,
				strconv.Itoa(item.MaxLevel),
			})
		}

		return p.Table(header, rows)
	},
}

func init() {
	rootCmd.AddCommand(cardsCmd)
	addPaginationFlags(cardsListCmd)
	cardsCmd.AddCommand(cardsListCmd)
}
