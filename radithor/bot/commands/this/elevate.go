package commands_this

import (
	"os"

	"radithor/bot/discord"
	"radithor/core"
	"radithor/store"
	"radithor/utils"

	"golang.org/x/sys/windows"
)

func elevate(ctx *discord.CommandContext, args []string) {
	if store.IsElevated && !utils.HasFlag(args, "ignorestore") {
		ctx.ReplyMsg("Already elevated.")
		return
	}

	verb := windows.StringToUTF16Ptr("runas")
	file := windows.StringToUTF16Ptr(store.ExecPath)
	dir := windows.StringToUTF16Ptr(store.ExecDir)

	err := windows.ShellExecute(0, verb, file, nil, dir, windows.SW_SHOW)
	if err != nil {
		ctx.ReplyMsg("Failed to elevate - %v", err)
		return
	}

	ctx.ReplyMsg("Relaunching...")

	core.RemoveMutex()
	os.Exit(0)
}
