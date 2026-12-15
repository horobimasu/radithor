package commands_internal

import (
	"radithor/bot/discord"
	"radithor/store"
)

func isDebugMode(ctx *discord.CommandContext, args []string) {
	ctx.ReplyMsg("In debug mode: `%t`", store.DEBUG_MODE_ENABLED)
}
