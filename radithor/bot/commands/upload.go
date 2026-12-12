package commands

import (
	"os"
	"path/filepath"
	"strings"

	"radithor/bot/discord"
	"radithor/utils"

	"github.com/bwmarrin/discordgo"
	"github.com/horobimasu/gotils"
	"golang.org/x/sys/windows"
)

func (*UploadCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) < 1 {
		ctx.ReplyMsg("You need to provide the path of the file to upload.")
		return
	}

	toUpload := strings.Join(args, " ")
	toUpload = gotils.ExpandPath(toUpload)

	info, err := os.Stat(toUpload)
	if err != nil {
		ctx.ReplyMsg("Failed to check provided file info - %v", err)
		return
	}

	if info.IsDir() {
		newPath, err := utils.ZipDir(toUpload)
		if err != nil {
			ctx.ReplyMsg("Failed to zip dir - %v", err)
			return
		}

		toUpload = newPath

		defer func() {
			windows.SetFileAttributes(
				windows.StringToUTF16Ptr(newPath),
				windows.FILE_ATTRIBUTE_NORMAL,
			)

			os.Remove(newPath)
		}()
	}

	msg, _ := ctx.ReplyMsg("Uploading...")

	file, err := os.Open(toUpload)
	if err != nil {
		ctx.DeleteMsg(msg.ID)
		ctx.ReplyMsg("Failed to open file - %v", err)
		return
	}

	defer file.Close()

	info, err = file.Stat()
	if err != nil {
		if utils.HasFlag(args, "debuggotoupload") {
			goto uploadFile
		}

		ctx.ReplyMsg("Failed to check file info - %v", err)
		return
	}

	if info.Size() > 8*1024*1024 { // todo, split the file
		over := info.Size() - 8*1024*1024

		ctx.DeleteMsg(msg.ID)
		ctx.ReplyMsg("The file is too large by %d bytes.", over)
		return
	}

uploadFile:
	ctx.DeleteMsg(msg.ID)
	ctx.SendComplexMsg(&discordgo.MessageSend{
		Reference: ctx.Message.Reference(),
		Files: []*discordgo.File{
			{
				Name:   filepath.Base(toUpload),
				Reader: file,
			},
		},
	})
}

func (*UploadCommand) Name() string {
	return "upload"
}

func (*UploadCommand) Info() string {
	return "Upload files to the server."
}

type UploadCommand struct{}
