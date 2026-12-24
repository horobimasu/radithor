package commands_internal

import (
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/core"
)

func listDiskFiles(ctx *discord.CommandContext, args []string) {
	diskFileInfo, err := core.GetAllDiskFiles("")
	if err != nil {
		ctx.ReplyMsg("Failed to get disk files - %v", err)
		return
	}

	if len(diskFileInfo) == 0 {
		ctx.ReplyMsg("There are no disk files.")
		return
	}

	var response strings.Builder

	response.WriteString("```\n")

	for _, info := range diskFileInfo {
		fmt.Fprintf(&response, "[%s] %s\n", info.Name, info.Path)
	}

	response.WriteString("```\n")

	ctx.ReplyMsg(response.String())
}
