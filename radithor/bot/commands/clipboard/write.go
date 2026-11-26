package commands_clipboard

import (
	"radithor/bot/discord"
	"radithor/funcs"

	"strings"
)

func write(ctx *discord.CommandContext, args []string) {
	text := strings.Join(args, " ")

	err := funcs.CopyToClipboard(text, false)
	if err != nil {
		ctx.ReplyMsg("Failed to copy to clipboard - %v", err)
		return
	}

	ctx.ReplyMsg("Successfully copied `%s` to the clipboard!", text)
}
