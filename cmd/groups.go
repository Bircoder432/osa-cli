package cmd

import (
	"context"

	"github.com/ThisIsHyum/osago"
	"github.com/ThisIsHyum/osago/types"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/thisishyum/osa-cli/config"
)

var groupsCmd = &cobra.Command{
	Use:   "groups",
	Short: "get groups",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		client := osago.NewClient(viper.GetString("url"), config.Timeout)
		campusId := viper.GetUint("campusId")
		groupId := viper.GetUint("groupId")
		name := viper.GetString("name")
		switch {
		case groupId != 0:
			group, err := client.GetGroup(ctx, groupId)
			cobra.CheckErr(err)
			printGroups(cmd, group)
		case name != "":
			if campusId == 0 {
				cobra.CheckErr("--campusId is required when using --name")
			}
			group, err := client.GetGroupByName(ctx, campusId, name)
			cobra.CheckErr(err)
			printGroups(cmd, group)
		case campusId != 0:
			groups, err := client.GetGroups(ctx, campusId)
			cobra.CheckErr(err)
			printGroups(cmd, groups...)
		default:
			cobra.CheckErr("provide one of --groupId, (--name and --campusId), or --campusId")
		}
	},
}

func init() {
	groupsCmd.Flags().Uint("campusId", 0, "id of campus")
	groupsCmd.Flags().Uint("groupId", 0, "id of group")
	groupsCmd.Flags().String("name", "", "name of group")
}

func printGroups(cmd *cobra.Command, groups ...types.StudentGroup) {
	tbl := table.NewWriter()
	tbl.AppendHeader(table.Row{"ID", "NAME", "CAMPUS_ID"})
	for _, group := range groups {
		tbl.AppendRow(table.Row{group.StudentGroupID, group.Name, group.CampusID})
	}
	cmd.Println(tbl.Render())
}
