package commands_clipboard

import (
	"strings"

	"radithor/bot/discord"
)

func (cmd *ClipboardCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) == 0 || !strings.HasPrefix(args[0], "-") {
		cmd.RunFlag(ctx, "-get", []string{})
		return
	}

	cmd.RunFlag(ctx, args[0], args[1:])
}

func (*ClipboardCommand) Name() string {
	return "clipboard"
}

func (*ClipboardCommand) Info() string {
	return "Do things with the clipboard."
}

// todo, add funcs to disable/enable history
func CreateCommand() *ClipboardCommand {
	cmd := &ClipboardCommand{}
	cmd.AddFlag("get", "Gets the current data copied and everything from the history.", get)
	cmd.AddFlag("write", "Writes data to the clipboard.", write)
	cmd.AddFlag("clear", "Clears the history or deletes certain things.", clear)

	return cmd
}

type ClipboardCommand struct {
	discord.FlagCommand
}
