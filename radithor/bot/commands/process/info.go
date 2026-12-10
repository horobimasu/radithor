package commands_process

import (
	"radithor/bot/discord"
)

func info(ctx *discord.CommandContext, args []string) {
	ctx.ReplyMsg("todo")
}
