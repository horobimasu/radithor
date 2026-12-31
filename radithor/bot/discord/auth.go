package discord

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"radithor/core"
	"radithor/store"

	"shared/config"

	"github.com/bwmarrin/discordgo"
)

var (
	serverOwner string

	whitelistedUsers []string

	noNeedToCheck bool
)

var FailedToInit bool

func InitWhitelistedUsers(ses *discordgo.Session, serverId string) error {
	allWhitelistedUsers := config.GetConfigString(store.WHITELISTED_OPERATOR_IDS)
	if allWhitelistedUsers == "" {
		noNeedToCheck = true
	}

	var ids []string

	for id := range strings.SplitSeq(allWhitelistedUsers, ";") {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}

		if strings.ToLower(id) == "%owner%" {
			server, err := ses.Guild(serverId)
			if err != nil {
				return err
			}

			serverOwner = server.OwnerID
			id = server.OwnerID
		}

		ids = append(ids, id)
	}

	if serverOwner == "" && store.DEBUG_MODE_ENABLED && store.DEBUG_MODE_ONLY_LET_OWNER_RUN_COMMANDS {
		server, err := ses.Guild(serverId)
		if err != nil {
			return err
		}

		serverOwner = server.OwnerID

		ownerName, _ := ses.GuildMember(serverId, serverOwner)

		core.LogInfo("[InitWhitelistedUsers] ownder of server %s (%s): %s (%s)",
			serverId,
			server.Name,
			serverOwner,
			ownerName.User.Username,
		)
	}

	if len(ids) == 0 {
		noNeedToCheck = true
		return nil
	}

	whitelistedUsers = ids
	return nil
}

func CheckCanRunCommand(user *discordgo.User) (bool, string) { // if the user can run the command, the message
	isOwner := serverOwner != "" && user.ID == serverOwner

	if store.DEBUG_MODE_ENABLED && store.DEBUG_MODE_ONLY_LET_OWNER_RUN_COMMANDS {
		if isOwner {
			return true, ""
		}

		return false, "Only the server owner can run commands in debug mode."
	}

	if FailedToInit {
		if isOwner {
			return true, ""
		}

		return false, "Only the server owner can run commands right now as whitelisted user data has failed to load."
	}

	if noNeedToCheck {
		return true, ""
	}

	if slices.Contains(whitelistedUsers, user.ID) {
		return true, ""
	}

	if len(core.PersistentConfig.WhitelistedOperatorIds) != 0 {
		hash := sha256.Sum256([]byte(user.ID))
		encoded := hex.EncodeToString(hash[:])

		if slices.Contains(core.PersistentConfig.WhitelistedOperatorIds, encoded) {
			return true, ""
		}
	}

	return false, "You are not whitelisted to use commands."
}
