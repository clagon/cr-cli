package cmd

import (
	"strconv"

	"github.com/spf13/cobra"
)

var locationCmd = &cobra.Command{
	Use:   "location",
	Short: "ロケーション（国・地域）に関する情報を取得する",
}

var locationListCmd = &cobra.Command{
	Use:   "list",
	Short: "ロケーションの一覧を取得する",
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

		locations, err := c.GetLocations(ctx, pag)
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(locations)
		}

		header := []string{"ID", "NAME", "COUNTRY CODE"}
		var rows [][]string
		for _, loc := range locations.Items {
			rows = append(rows, []string{
				strconv.Itoa(loc.Id),
				loc.Name,
				loc.CountryCode,
			})
		}

		return p.Table(header, rows)
	},
}

var locationGetCmd = &cobra.Command{
	Use:   "get <ID>",
	Short: "ロケーション詳細を取得する",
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

		loc, err := c.GetLocation(ctx, args[0])
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(loc)
		}

		country := "-"
		if loc.IsCountry {
			country = loc.CountryCode
		}

		pairs := [][2]string{
			{"ID", strconv.Itoa(loc.Id)},
			{"NAME", loc.Name},
			{"COUNTRY", country},
		}

		return p.KeyValue(pairs)
	},
}

func init() {
	rootCmd.AddCommand(locationCmd)

	addPaginationFlags(locationListCmd)
	locationCmd.AddCommand(locationListCmd)

	locationCmd.AddCommand(locationGetCmd)
}
