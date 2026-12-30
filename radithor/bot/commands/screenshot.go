package commands

import (
	"strconv"

	"radithor/bot/discord"
	"radithor/funcs"
	"radithor/utils"

	"github.com/bwmarrin/discordgo"
)

func (*ScreenshotCommand) Exec(ctx *discord.CommandContext, args []string) {
	if utils.HasFlag(args, "enablecache") {
		funcs.SetDisplayMonitorsCached(true)

		ctx.ReplyMsg("Enabled display monitor caching.")
		return
	}

	if utils.HasFlag(args, "disablecache") {
		funcs.SetDisplayMonitorsCached(false)

		ctx.ReplyMsg("Disabled display monitor caching.")
		return
	}

	var screen int

	if len(args) == 1 {
		num, err := strconv.Atoi(args[0])
		if err == nil {
			screen = num
		}
	}

	pic, err := funcs.CaptureScreen(screen, !utils.HasFlag(args, "nocursor"))
	if err != nil {
		ctx.ReplyMsg("Failed to take screenshot - %v", err)
		return
	}

	ctx.SendComplexMsg(&discordgo.MessageSend{
		Reference: ctx.Message.Reference(),
		Files: []*discordgo.File{{
			Name:   "ss.jpg",
			Reader: pic,
		}},
	})
}

func (*ScreenshotCommand) Name() string {
	return "ss, screenshot"
}

func (*ScreenshotCommand) Info() string {
	return "Takes a screenshot of the screen."
}

type ScreenshotCommand struct{}
