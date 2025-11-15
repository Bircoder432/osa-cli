package admin

import (
	"context"

	"github.com/ThisIsHyum/osago"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/thisishyum/osa-cli/config"
)

var newParserCmd = &cobra.Command{
	Use:   "newParser",
	Short: " reate a new parser for a college",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		url := viper.GetString("url")
		token := viper.GetString("token")

		collegeName := viper.GetString("collegeName")
		campusNames := viper.GetStringSlice("campusNames")
		if collegeName == "" {
			cobra.CheckErr("collegeName is required")
		}
		if len(campusNames) == 0 {
			cobra.CheckErr("flag --campusNames is required (at least one value)")
		}
		client := osago.NewAdminClient(url, token, config.Timeout)
		token, err := client.NewParser(ctx, collegeName, campusNames)
		cobra.CheckErr(err)
		cmd.Println("New parser created with token:", token)
	},
}

func init() {
	newParserCmd.Flags().String("collegeName", "", "Name of the college for which to create a new parser")
	newParserCmd.Flags().StringSlice("campusNames", []string{}, "Names of campuses to include in the new parser")
}
