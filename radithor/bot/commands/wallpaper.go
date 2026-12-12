package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"unsafe"

	"radithor/bot/discord"
	"radithor/utils"
	"radithor/utils/discord_utils"

	"github.com/bwmarrin/discordgo"
	"github.com/horobimasu/windowsx"
	"golang.org/x/sys/windows"
)

func (*WallpaperCommand) Exec(ctx *discord.CommandContext, args []string) {
	if utils.HasFlag(args, "get") {
		var buffer [windows.MAX_PATH]uint16

		err := windowsx.SystemParametersInfo(
			windowsx.SPI_GETDESKWALLPAPER,
			uint32(len(buffer)),
			unsafe.Pointer(&buffer[0]),
			0,
		)

		if err != nil {
			ctx.ReplyMsg("Failed to get wallpaper - %v", err)
			return
		}

		fileName := windows.UTF16ToString(buffer[:])

		data, err := os.ReadFile(fileName)
		if err != nil {
			ctx.ReplyMsg("Failed to read wallpaper - %v", err)
			return
		}

		ctx.SendComplexMsg(&discordgo.MessageSend{
			Reference: ctx.Message.Reference(),
			Files: []*discordgo.File{
				{
					Name:   filepath.Base(fileName),
					Reader: bytes.NewReader(data),
				},
			},
		})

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

	defer os.Remove(path)

	err = windowsx.SystemParametersInfo(
		windowsx.SPI_SETDESKWALLPAPER,
		0,
		unsafe.Pointer(windows.StringToUTF16Ptr(path)),
		windowsx.SPIF_SENDCHANGE|windowsx.SPIF_UPDATEINIFILE,
	)

	if err != nil {
		ctx.ReplyMsg("Failed to set wallpaper - %v", err)
		return
	}

	ctx.ReplyMsg("Successfully set wallpaper!")
}

func (*WallpaperCommand) Name() string {
	return "wallpaper"
}

func (*WallpaperCommand) Info() string {
	return "Set or get the desktop wallpaper."
}

type WallpaperCommand struct{}
