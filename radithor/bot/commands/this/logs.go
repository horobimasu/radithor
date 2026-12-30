package commands_this

import (
	"bytes"

	"radithor/bot/discord"
	"radithor/core"
	"radithor/utils"

	"github.com/bwmarrin/discordgo"
)

func logs(ctx *discord.CommandContext, args []string) {
	file, _, err := core.GetLogsFilePath()
	if err != nil {
		ctx.ReplyMsg("Failed to get the logs file - %v", err)
		return
	}

	var logsData []byte
	defer clear(logsData)

	err = file.WithData(func(data []byte) error {
		logsData = bytes.Clone(data)
		return nil
	})

	if err != nil {
		ctx.ReplyMsg("Failed to get logs - %v", err)
		return
	}

	ctx.SendComplexMsg(&discordgo.MessageSend{
		Reference: ctx.Message.Reference(),
		Files: []*discordgo.File{{
			Name:        "logs.txt",
			ContentType: "text/plain",
			Reader:      bytes.NewReader(logsData),
		}},
	})

	if !utils.HasFlag(args, "dontdelete") {
		file.WriteDataAndSave([]byte{})
	}
}
