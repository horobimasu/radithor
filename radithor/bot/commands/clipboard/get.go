package commands_clipboard

import (
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/funcs"

	"github.com/horobimasu/winboard"
)

func get(ctx *discord.CommandContext, args []string) {
	var response strings.Builder

	lastText, err := funcs.GetClipboardText()
	if err != nil {
		ctx.ReplyMsg(fmt.Sprintf("Failed to get clipboard text - %v", err))
		return
	}

	response.WriteString("```\n")
	response.WriteString("text:\n")
	response.WriteString(lastText)
	response.WriteString("\n```")

	history, err := winboard.GetClipboardHistory()
	if err != nil {
		ctx.ReplyMsg(response.String())

		ctx.ReplyMsg(fmt.Sprintf("Failed to get clipboard history - %v", err))
		return
	}

	response.WriteString("\n```\n")
	response.WriteString("history:\n")

	for i, text := range history {
		fmt.Fprintf(&response, "[%d]: %s\n", i+1, text)
	}

	response.WriteString("\n```")

	ctx.ReplyMsg(response.String())
}
