package commands_internal

import (
	"strings"

	"radithor/bot/discord"
)

func (cmd *InternalCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) == 0 || !strings.HasPrefix(args[0], "-") {
		ctx.ReplyMsg("You need to provide a flag.")
		return
	}

	cmd.RunFlag(ctx, args[0], args[1:])
}

func (*InternalCommand) Name() string {
	return "internal"
}

func (*InternalCommand) Info() string {
	return "Do things with Radithor's internals."
}

func CreateCommand() *InternalCommand {
	cmd := &InternalCommand{}
	cmd.AddFlag("listDiskFiles", "List all disk files.", listDiskFiles)
	cmd.AddFlag("setConfig", "Sets a persistent config setting.", setConfig)
	cmd.AddFlag("isDebugMode", "Check the status of debug mode.", isDebugMode)
	cmd.AddFlag("fingerprint", "Gets the unhashed and hashed device fingerprint.", fingerprint)
	cmd.AddFlag("getState", "Gets Radithor's state.", getState)
	cmd.AddFlag("whitelist", "Manage users whitelist to running commands.", whitelist)

	return cmd
}

type InternalCommand struct {
	discord.FlagCommand
}
