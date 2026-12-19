package bot

import (
	"strings"

	commands_clipboard "radithor/bot/commands/clipboard"
	commands_internal "radithor/bot/commands/internals"
	commands_process "radithor/bot/commands/process"
	commands_screen "radithor/bot/commands/screen"
	commands_this "radithor/bot/commands/this"

	"radithor/bot/commands"
	"radithor/bot/discord"
	"radithor/core"
)

type FlagCommand interface {
	discord.Command
	GetFlags() []discord.Flag
}

var commandsList = make(map[string]discord.Command)
var commandAliases = make(map[string]discord.Command)

func RegisterCommands() {
	cmds := []discord.Command{
		commands_this.CreateCommand(),
		commands_internal.CreateCommand(),
		commands_screen.CreateCommand(),
		commands_clipboard.CreateCommand(),
		commands_process.CreateCommand(),

		&commands.PingCommand{},
		&commands.NotifCommand{},
		&commands.ScreenshotCommand{},
		&commands.NotifExCommand{},
		&commands.DownloadCommand{},
		&commands.RunCommand{},
		&commands.TreeCommand{},
		&commands.UploadCommand{},
		&commands.JumpscareCommand{},
		&commands.WebcamCommand{},
		&commands.WallpaperCommand{},
		&commands.MicrophoneCommand{},
	}

	for _, cmd := range cmds {
		parts := strings.Split(cmd.Name(), ",")

		commandsList[parts[0]] = cmd

		for _, alias := range parts[1:] {
			commandAliases[alias] = cmd
		}
	}

	core.LogInfo("[RegisterCommands] commands: %v", commandsList)
	core.LogInfo("[RegisterCommands] command aliases: %v", commandAliases)
}
