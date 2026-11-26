package commands_clipboard

import (
	"radithor/bot/discord"
	"radithor/funcs"
	"radithor/utils"

	"github.com/horobimasu/winboard"
)

func clear(ctx *discord.CommandContext, args []string) {
	if len(args) < 1 {
		ctx.ReplyMsg("You need to provide a flag: -history, -text")
		return
	}

	if utils.HasFlag(args, "history") {
		cleared, err := winboard.ClearClipboardHistory()
		if err != nil {
			ctx.ReplyMsg("Failed to clear clipboard history - %v", err)
			return
		}

		if !cleared {
			ctx.ReplyMsg("Clipboard history not enabled or is empty.")
			return
		}

		ctx.ReplyMsg("Successfully cleared clipboard history!")
	}

	if utils.HasFlag(args, "text") {
		err := funcs.CopyToClipboard("", true)
		if err != nil {
			ctx.ReplyMsg("Failed to clear clipboard text - %v", err)
			return
		}

		ctx.ReplyMsg("Successfully cleared clipboard text!")
	}
}
