package commands

import (
	"os"
	"runtime"
	"time"

	"radithor/bot/discord"
	"radithor/core"
	"radithor/funcs"
	"radithor/utils"
	"radithor/utils/discord_utils"

	"github.com/horobimasu/windowsx"
)

func (*JumpscareCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) < 1 {
		ctx.ReplyMsg("You need to provide an image.")
		return
	}

	urls := discord_utils.GetUrls(ctx)
	if len(urls) < 1 {
		ctx.ReplyMsg("You need to provide an image.")
		return
	}

	path, err := utils.DownloadFile(urls[0], os.TempDir())
	if err != nil {
		ctx.ReplyMsg("Failed to download image - %v", err)
		return
	}

	timeout := 650

	number, found := utils.FindNumber(args)
	if found {
		timeout = number
	}

	runtime.LockOSThread()

	defer func() {
		os.Remove(path)

		if core.PersistentConfig.CommandSettings.JumpscareDisableInputsUntilFinished {
			windowsx.BlockInput(false)
		}

		runtime.UnlockOSThread()
	}()

	if core.PersistentConfig.CommandSettings.JumpscareDisableInputsUntilFinished {
		windowsx.BlockInput(true)
	}

	if core.PersistentConfig.CommandSettings.JumpscareMaxBrightnessBefore {
		funcs.SetScreenBrightness(100)
	}

	triggerScare := make(chan struct{})

	go func() {
		defer close(triggerScare)

		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		err := funcs.ShowJumpscareWindow(path)
		if err != nil {
			ctx.ReplyMsg("Failed to jumpscare - %v", err)
			return
		}
	}()

	go func() {
		time.Sleep(time.Duration(timeout) * time.Millisecond)
		funcs.ClearJumpscareWindow()
	}()

	ctx.ReplyMsg("Successfully jumpscared!")
	<-triggerScare
}

func (*JumpscareCommand) Name() string {
	return "jumpscare"
}

func (*JumpscareCommand) Info() string {
	return "Creates a fullscreen image for a short time with sound."
}

type JumpscareCommand struct{}
