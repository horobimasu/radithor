package commands_internal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"radithor/bot/discord"
	"radithor/core"
	"radithor/utils"
	"slices"
	"strings"
)

// .internal -whitelist -clear
// .internal -whitelist @user
// .internal -whitelist -remove @user
func whitelist(ctx *discord.CommandContext, args []string) {
	if utils.HasFlags(args, []string{"list", "get"}) {
		var reply strings.Builder
		reply.WriteString("Whitelisted operater ID hashes:\n```\n")

		for _, hash := range core.PersistentConfig.WhitelistedOperatorIds {
			fmt.Fprintf(&reply, "%s\n", hash)
		}

		reply.WriteString("```")

		ctx.ReplyMsg(reply.String())
		return
	}

	if utils.HasFlags(args, []string{"clear", "reset"}) {
		core.PersistentConfig.WhitelistedOperatorIds = []string{}

		err := core.SavePersistenConfig()
		if err != nil {
			ctx.ReplyMsg("Failed to clear whitelist data - %v", err)
			return
		}

		ctx.ReplyMsg("Successfully cleared whitelist data!")
		return
	}

	if utils.HasFlag(args, "remove") {
		for _, user := range ctx.Message.Mentions {
			hash := sha256.Sum256([]byte(user.ID))
			encoded := hex.EncodeToString(hash[:])

			core.PersistentConfig.WhitelistedOperatorIds = slices.DeleteFunc(
				core.PersistentConfig.WhitelistedOperatorIds,
				func(str string) bool {
					return str == encoded
				})
		}

		err := core.SavePersistenConfig()
		if err != nil {
			ctx.ReplyMsg("Failed to save whitelist data - %v", err)
			return
		}

		ctx.ReplyMsg("Successfully updated whitelist data!") // lol
		return
	}

	var reply strings.Builder
	reply.WriteString("Successfully whitelisted:\n```\n")

	for _, user := range ctx.Message.Mentions {
		hash := sha256.Sum256([]byte(user.ID))
		encoded := hex.EncodeToString(hash[:])

		core.PersistentConfig.WhitelistedOperatorIds = append(
			core.PersistentConfig.WhitelistedOperatorIds,
			encoded,
		)

		fmt.Fprintf(&reply, "%s (%s)\n", user.Username, user.ID)
	}

	err := core.SavePersistenConfig()
	if err != nil {
		ctx.ReplyMsg("Failed to save whitelist data - %v", err)
		return
	}

	reply.WriteString("```")
	ctx.ReplyMsg(reply.String())
}
