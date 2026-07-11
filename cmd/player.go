package cmd

import (
	"fmt"
	"strconv"

	"github.com/clagon/cr-cli/internal/crtag"
	"github.com/spf13/cobra"
)

var playerCmd = &cobra.Command{
	Use:   "player",
	Short: "プレイヤーに関する情報を取得する",
}

var playerGetCmd = &cobra.Command{
	Use:   "get <TAG>",
	Short: "プレイヤー情報を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		player, err := c.GetPlayer(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(player)
		}

		clanStr := "-"
		if player.Clan.Tag != "" {
			clanStr = fmt.Sprintf("%s (%s)", player.Clan.Name, player.Clan.Tag)
		}

		pairs := [][2]string{
			{"NAME", player.Name},
			{"TAG", player.Tag},
			{"LEVEL", strconv.Itoa(player.ExpLevel)},
			{"TROPHIES", strconv.Itoa(player.Trophies)},
			{"BEST TROPHIES", strconv.Itoa(player.BestTrophies)},
			{"WINS", strconv.Itoa(player.Wins)},
			{"LOSSES", strconv.Itoa(player.Losses)},
			{"BATTLE COUNT", strconv.Itoa(player.BattleCount)},
			{"CLAN", clanStr},
			{"ARENA", string(player.Arena.Name)},
		}

		return p.KeyValue(pairs)
	},
}

var playerChestsCmd = &cobra.Command{
	Use:   "chests <TAG>",
	Short: "プレイヤーの今後の宝箱の獲得予定を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		chests, err := c.GetPlayerUpcomingChests(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(chests)
		}

		header := []string{"INDEX", "NAME"}
		var rows [][]string
		for _, chest := range chests.Items {
			rows = append(rows, []string{
				strconv.Itoa(chest.Index),
				string(chest.Name),
			})
		}

		return p.Table(header, rows)
	},
}

var playerBattlesCmd = &cobra.Command{
	Use:   "battles <TAG>",
	Short: "プレイヤーのバトル履歴を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := withContextTimeout(cmd)
		defer cancel()

		c, err := newClient()
		if err != nil {
			return err
		}

		battles, err := c.GetPlayerBattles(ctx, crtag.Normalize(args[0]))
		if err != nil {
			return wrapAPIError(err)
		}

		p := newPrinter(cmd)
		if flagJSON {
			return p.JSON(battles)
		}

		header := []string{"TIME", "TYPE", "GAME MODE", "RESULT"}
		var rows [][]string
		for _, battle := range *battles {
			result := "-"
			if len(battle.Team) > 0 && len(battle.Opponent) > 0 {
				teamCrowns := battle.Team[0].Crowns
				opponentCrowns := battle.Opponent[0].Crowns
				var outcome string
				if teamCrowns > opponentCrowns {
					outcome = "WIN"
				} else if teamCrowns < opponentCrowns {
					outcome = "LOSS"
				} else {
					outcome = "DRAW"
				}
				result = fmt.Sprintf("%s (%d-%d)", outcome, teamCrowns, opponentCrowns)
			}

			rows = append(rows, []string{
				battle.BattleTime,
				string(battle.Type),
				battle.GameMode.Name,
				result,
			})
		}

		return p.Table(header, rows)
	},
}

func init() {
	rootCmd.AddCommand(playerCmd)
	playerCmd.AddCommand(playerGetCmd)
	playerCmd.AddCommand(playerChestsCmd)
	playerCmd.AddCommand(playerBattlesCmd)
}
