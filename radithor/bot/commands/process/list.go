package commands_process

import (
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/utils"
)

func list(ctx *discord.CommandContext, args []string) {
	if utils.HasFlag(args, "visible") || utils.HasFlag(args, "desktop") || utils.HasFlag(args, "windows") {
		windows, err := utils.GetAllVisibleProcs()
		if err != nil {
			ctx.ReplyMsg("Failed to get processes - %v", err)
			return
		}

		var response strings.Builder
		response.WriteString("```\n")

		for _, proc := range windows {
			fmt.Fprintf(&response, "[%d] %s (%s)\n", proc.Info.Pid, proc.Title, proc.Info.Name)
		}

		response.WriteString("```\n")
		ctx.ReplyMsg(response.String())
	}

	procs, err := utils.GetAllRunningProcs()
	if err != nil {
		ctx.ReplyMsg("Failed to get processes - %v", err)
		return
	}

	var response strings.Builder
	response.WriteString("```\n")

	for _, proc := range procs {
		path, err := utils.GetProcFullPathFromPid(proc.Pid)
		if err == nil {
			fmt.Fprintf(&response, "[%d] %s (%s)\n", proc.Pid, proc.Name, path)
			continue
		}

		fmt.Fprintf(&response, "[%d] %s\n", proc.Pid, proc.Name)
	}

	response.WriteString("```\n")
	ctx.ReplyMsg(response.String())
}
