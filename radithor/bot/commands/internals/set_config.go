package commands_internal

import (
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/core"

	"github.com/horobimasu/gotils"
)

// todo, test
func setConfig(ctx *discord.CommandContext, args []string) {
	if len(args) >= 1 && strings.ToLower(args[0]) == "-get" {
		data := gotils.GetStructData(core.PersistentConfig.CommandSettings)

		var response strings.Builder
		response.WriteString("```\n")

		for name, value := range data {
			fmt.Fprintf(&response, "%s: %v\n", name, value)
		}

		response.WriteString("```")

		ctx.ReplyMsg(response.String())
		return
	}

	// todo
	// currently they can only be name and value
	// remember to change in fututre
	if len(args) != 2 {
		ctx.ReplyMsg("You need to provide a name and value")
		return
	}

	name := strings.ToLower(args[0])
	value := strings.ToLower(args[1]) == "true"

	err := gotils.SetStructValueByJsonTag(&core.PersistentConfig.CommandSettings, name, value)
	if err != nil {
		ctx.ReplyMsg("Failed to set config - %v", err)
		return
	}

	err = core.SavePersistenConfig()
	if err != nil {
		ctx.ReplyMsg("Failed to save persistent config - %v", err)
		return
	}

	ctx.ReplyMsg("Successfully saved config!")
}
