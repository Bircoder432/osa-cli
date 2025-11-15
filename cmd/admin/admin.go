package admin

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/thisishyum/osa-cli/config"
)

var AdminCmd = &cobra.Command{
	Use:   "admin",
	Short: "admin commands for parser management",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfgFile, err := cmd.Flags().GetString("config")
		cobra.CheckErr(err)
		if err := config.InitConfig(cfgFile, cmd); err != nil {
			return err
		}
		if viper.GetString("token") == "" {
			return errors.New("token is empty")
		}
		return nil
	},
}

func init() {
	AdminCmd.AddCommand(newParserCmd)
	AdminCmd.AddCommand(deleteParserCmd)
}
