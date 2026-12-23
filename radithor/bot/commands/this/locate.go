package commands_this

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"radithor/bot/discord"
	"radithor/store"
	"radithor/utils"
)

func locate(ctx *discord.CommandContext, args []string) {
	execPath, err := os.Executable()
	if err != nil {
		ctx.ReplyMsg("Failed to get running file - %v", err)
		return
	}

	cleaned, err := filepath.EvalSymlinks(execPath)
	if err != nil {
		ctx.ReplyMsg("```\n%s\n```", execPath)
		return
	}

	if utils.HasFlag(args, "updatestatewithcleaned") {
		store.ExecPath = cleaned
		store.ExecDir = filepath.Dir(cleaned)
	}

	var reply strings.Builder
	reply.WriteString("```\n")
	fmt.Fprintf(&reply, "direct: %s\n", execPath)
	fmt.Fprintf(&reply, "cleaned: %s\n", cleaned)
	reply.WriteString("```")

	ctx.ReplyMsg(reply.String())
}
