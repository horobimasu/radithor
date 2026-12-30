package commands_process

import (
	"strings"

	"radithor/bot/discord"
)

func (cmd *ProcessCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) == 0 || !strings.HasPrefix(args[0], "-") {
		ctx.ReplyMsg("You need to provide a flag.")
		return
	}

	cmd.RunFlag(ctx, args[0], args[1:])
}

func (*ProcessCommand) Name() string {
	return "process, proc"
}

func (*ProcessCommand) Info() string {
	return "Do things with running processes."
}

func CreateCommand() *ProcessCommand {
	cmd := &ProcessCommand{}
	cmd.AddFlag("kill", "Kill a process or window based on its PID, class name, window text or name.", kill)
	cmd.AddFlag("list", "Lists all processes.", list)
	cmd.AddFlag("info", "Get info on a process from its PID, class name, window text or name.", info)

	return cmd
}

type ProcessCommand struct {
	discord.FlagCommand
}
