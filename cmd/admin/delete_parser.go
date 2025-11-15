package admin

import (
	"context"
	"strconv"

	"github.com/ThisIsHyum/osago"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/thisishyum/osa-cli/config"
)

var deleteParserCmd = &cobra.Command{
	Use:   "deleteParser",
	Short: "delete a parser",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		url := viper.GetString("url")
		token := viper.GetString("token")
		client := osago.NewAdminClient(url, token, config.Timeout)
		id, err := strconv.ParseUint(args[0], 10, 64)
		cobra.CheckErr(err)
		err = client.DeleteParser(ctx, uint(id))
		cobra.CheckErr(err)
		cmd.Println("successful deleted")
	},
}
