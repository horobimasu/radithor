package bot

import (
	commands_clipboard "radithor/bot/commands/clipboard"
	commands_internal "radithor/bot/commands/internals"
	commands_screen "radithor/bot/commands/screen"
	commands_this "radithor/bot/commands/this"

	"radithor/bot/commands"
	"radithor/bot/discord"
)

type FlagCommand interface {
	discord.Command
	GetFlags() []discord.Flag
}

var commandsList = make(map[string]discord.Command)

func RegisterCommands() {
	cmds := []discord.Command{
		commands_this.CreateCommand(),
		commands_internal.CreateCommand(),
		commands_screen.CreateCommand(),
		commands_clipboard.CreateCommand(),

		&commands.PingCommand{},
		&commands.NotifCommand{},
		&commands.ScreenshotCommand{},
		&commands.NotifExCommand{},
		&commands.DownloadCommand{},
		&commands.RunCommand{},
	}

	for _, cmd := range cmds {
		commandsList[cmd.Name()] = cmd
	}
}
