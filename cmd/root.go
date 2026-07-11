package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/clagon/cr-cli/internal/printer"
	"github.com/clagon/crgo"
	"github.com/spf13/cobra"
)

var (
	flagToken string
	flagJSON  bool
)

var rootCmd = &cobra.Command{
	Use:           "cr-cli",
	Short:         "Clash Royale API を操作するCLIツール",
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return ExecuteContext(context.Background())
}

// ExecuteContext runs the root command with the given context.
func ExecuteContext(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "APIトークン (未指定時は環境変数 CR_API_TOKEN)")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "生JSONを出力")
}

// 優先順位: --token フラグ > 環境変数 CR_API_TOKEN
func resolveToken() (string, error) {
	if flagToken != "" {
		return flagToken, nil
	}
	if v := os.Getenv("CR_API_TOKEN"); v != "" {
		return v, nil
	}
	return "", errors.New("APIトークンが指定されていません。--token フラグか環境変数 CR_API_TOKEN を設定してください")
}

var clientFactory = func(token string, opts ...crgo.ClientOption) (*crgo.Client, error) {
	return crgo.NewClient(token, opts...)
}

var clientOpts []crgo.ClientOption

func newClient() (*crgo.Client, error) {
	token, err := resolveToken()
	if err != nil {
		return nil, err
	}
	return clientFactory(token, clientOpts...)
}

func newPrinter(cmd *cobra.Command) *printer.Printer {
	return printer.New(cmd.OutOrStdout())
}

func withContextTimeout(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	return context.WithTimeout(cmd.Context(), 30*time.Second)
}

func wrapAPIError(err error) error {
	var apiErr *crgo.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 400:
			return fmt.Errorf("リクエストが不正です: %w", err)
		case 403:
			return fmt.Errorf("認証に失敗しました。トークンと許可IPアドレスを確認してください: %w", err)
		case 404:
			return fmt.Errorf("指定されたリソースが見つかりません: %w", err)
		case 429:
			return fmt.Errorf("リクエスト制限に達しました。しばらく待って再実行してください: %w", err)
		case 503:
			return fmt.Errorf("APIがメンテナンス中です: %w", err)
		default:
			return fmt.Errorf("APIエラーが発生しました: %w", err)
		}
	}
	return err
}

func addPaginationFlags(cmd *cobra.Command) {
	cmd.Flags().Int("limit", 0, "最大取得件数")
	cmd.Flags().String("after", "", "このカーソルより後のデータを取得")
	cmd.Flags().String("before", "", "このカーソルより前のデータを取得")
}

func paginationFromFlags(cmd *cobra.Command) (*crgo.PaginationOptions, error) {
	limit, err := cmd.Flags().GetInt("limit")
	if err != nil {
		return nil, err
	}
	after, err := cmd.Flags().GetString("after")
	if err != nil {
		return nil, err
	}
	before, err := cmd.Flags().GetString("before")
	if err != nil {
		return nil, err
	}

	if limit < 0 {
		return nil, errors.New("--limit には 0 以上の整数を指定してください")
	}

	if after != "" && before != "" {
		return nil, errors.New("--after と --before は同時に指定できません")
	}

	if limit == 0 && after == "" && before == "" {
		return nil, nil
	}

	return &crgo.PaginationOptions{
		Limit:  limit,
		After:  after,
		Before: before,
	}, nil
}
