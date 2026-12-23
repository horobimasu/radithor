package commands_this

import (
	"radithor/bot/discord"
	"radithor/funcs"
	"radithor/utils"
)

func protect(ctx *discord.CommandContext, args []string) {
	if utils.HasFlags(args, []string{"true", "enable", "on"}) {
		err := funcs.SetCritical(true)
		if err != nil {
			ctx.ReplyMsg("Failed to set process as critical - %v", err)
		} else {
			ctx.ReplyMsg("Successfully set critical status!")
		}

		err = funcs.DenyTerminate(true)
		if err != nil {
			ctx.ReplyMsg("Failed to deny termination - %v", err)
			return
		} else {
			ctx.ReplyMsg("Successfully denied termination!")
		}

		return
	}

	if utils.HasFlags(args, []string{"false", "disable", "off"}) {
		err := funcs.SetCritical(false)
		if err != nil {
			ctx.ReplyMsg("Failed to remove critical status - %v", err)
		} else {
			ctx.ReplyMsg("Successfully removed critical status!")
		}

		err = funcs.DenyTerminate(false)
		if err != nil {
			ctx.ReplyMsg("Failed to allow termination - %v", err)
			return
		} else {
			ctx.ReplyMsg("Successfully allowed termination!")
		}

		return
	}

	ctx.ReplyMsg("You need to provide a flag: -true or -false")
}
