package commands_this

import (
	"fmt"
	"os"
	"time"

	"radithor/bot/discord"
	"radithor/core/core_funcs"
	"radithor/utils"
)

func wipe(ctx *discord.CommandContext, args []string) {
	// in case there are 2 radithors running with the same fingerprint
	num, found := utils.FindNumber(args)
	if found == true && os.Getpid() != num {
		ctx.ReplyMsg("Will not exit as current PID is %d", os.Getpid())
		return
	}

	msg, _ := ctx.ReplyMsg("Successfully wiped!")

	err := ctx.Session.Close()
	if err != nil {
		ctx.EditMsg(msg.ID, fmt.Sprintf("Failed to close bot session - %v", err))
	}

	err = core_funcs.Wipe(utils.HasFlag(args, "cipher"))
	if err == nil {
		return
	}

	err = ctx.Session.Open()
	if err != nil {
		time.Sleep(50 * time.Millisecond)
		ctx.EditMsg(msg.ID, fmt.Sprintf("Failed to wipe - %v", err))
	}
}
