package commands_this

import (
	"radithor/bot/discord"
	"radithor/core/core_funcs"
	"radithor/utils"

	"github.com/bwmarrin/discordgo"
)

func move(ctx *discord.CommandContext, args []string) {
	newPath := utils.UnwrapQuotes(args)

	var msg *discordgo.Message

	if newPath == "" {
		msg, _ = ctx.ReplyMsg("Searching for new location...")
	} else {
		msg, _ = ctx.ReplyMsg("Relocating to directory: `%s`", newPath)
	}

	var relocatedTo string

	triggerRelocation := make(chan struct{})

	err := core_funcs.Relocate(newPath, &relocatedTo, triggerRelocation)
	if err != nil {
		ctx.DeleteMsg(msg.ID)
		ctx.ReplyMsg("Failed to relocate - %v", err)
		return
	}

	ctx.DeleteMsg(msg.ID)
	ctx.ReplyMsg("Relocating to `%s`", relocatedTo)

	close(triggerRelocation)
}
