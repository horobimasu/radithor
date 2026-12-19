package commands

import (
	"radithor/bot/discord"

	"github.com/bwmarrin/discordgo"
	"github.com/horobimasu/wincam"
)

func (*WebcamCommand) Exec(ctx *discord.CommandContext, args []string) {
	pic, err := wincam.CaptureWebcam()
	if err != nil {
		ctx.ReplyMsg("Failed to capture webcam - %v", err)
		return
	}

	ctx.SendComplexMsg(&discordgo.MessageSend{
		Reference: ctx.Message.Reference(),
		Files: []*discordgo.File{{
			Name:   "cam.jpg",
			Reader: pic,
		}},
	})
}

func (*WebcamCommand) Name() string {
	return "webcam, cam, camera, cc"
}

func (*WebcamCommand) Info() string {
	return "Take pictures through the webcam."
}

type WebcamCommand struct{}
