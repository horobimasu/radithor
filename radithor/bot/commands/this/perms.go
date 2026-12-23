package commands_this

import (
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/utils"

	"golang.org/x/sys/windows"
)

func perms(ctx *discord.CommandContext, args []string) {
	proc := windows.CurrentProcess()

	privileges, err := utils.GetPrivilegesByHandle(proc)
	if err != nil {
		ctx.ReplyMsg("Failed to get privileges - %v", err)
		return
	}

	var reply strings.Builder
	reply.WriteString("```\n")

	for _, privilege := range privileges {
		if privilege.Err != nil {
			fmt.Fprintf(&reply, "[%s] %s - %v\n", privilege.Status, privilege.Name, privilege.Err)
			continue
		}

		fmt.Fprintf(&reply, "[%s] %s\n", privilege.Status, privilege.Name)
	}

	reply.WriteString("```")

	ctx.ReplyMsg(reply.String())
}
