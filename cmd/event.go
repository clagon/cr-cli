package cmd

import (
	"github.com/spf13/cobra"
)

var eventCmd = &cobra.Command{
	Use:   "event",
	Short: "イベントに関する情報を取得する",
}

var eventListCmd = &cobra.Command{
	Use:   "list",
	Short: "イベントの一覧を取得する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		events, err := c.GetTrailEvents(ctx)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(events)
		}

		header := []string{"EVENT TAG", "TITLE"}
		var rows [][]string
		for _, event := range *events {
			rows = append(rows, []string{
				event.EventTag,
				string(event.Title),
			})
		}

		return p.Table(header, rows)
	},
}

func init() {
	rootCmd.AddCommand(eventCmd)
	eventCmd.AddCommand(eventListCmd)
}
