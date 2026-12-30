package commands_internal

import (
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/store"
	"radithor/utils"
)

func getState(ctx *discord.CommandContext, args []string) {
	if utils.HasFlag(args, "resetstate") {
		store.InitState()

		ctx.ReplyMsg("Resetted state.")
		return
	}

	if !store.DEBUG_MODE_ENABLED {
		return
	}

	var response strings.Builder
	response.WriteString("```\n")

	fmt.Fprintf(&response, "IsElevated: %t\n", store.IsElevated)
	fmt.Fprintf(&response, "ExecPath: %s\n", store.ExecPath)
	fmt.Fprintf(&response, "ExecDir: %s\n", store.ExecDir)
	fmt.Fprintf(&response, "IsAds: %t\n", store.IsAds)
	fmt.Fprintf(&response, "InPanicMode: %t\n", store.InPanicMode)
	fmt.Fprintf(&response, "IsDiskFileDataEncryptionKeySet: %t\n", store.IsDiskFileDataEncryptionKeySet)
	fmt.Fprintf(&response, "IsDpiAware: %t\n", store.IsDpiAware)

	fmt.Fprintf(&response, "DeviceFingerprint: %x\n", store.DeviceFingerprint)
	fmt.Fprintf(&response, "DiskFileDataEncryptionKey: %x\n", store.DiskFileDataEncryptionKey)

	response.WriteString("```")

	ctx.ReplyMsg(response.String())
}
