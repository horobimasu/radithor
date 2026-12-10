package commands

import (
	"strconv"
	"strings"

	"radithor/bot/discord"
	"radithor/utils"
)

// todo, add -ads flag
// todo, add -size flag
func (*TreeCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) < 1 {
		ctx.ReplyMsg("You need to provide a path and/or a depth.")
		return
	}

	joinedArgs := strings.Join(args, " ")

	var rootDir string
	var depth int

	unwrapped := utils.UnwrapQuotesStr(joinedArgs)
	if unwrapped != "" {
		rootDir = unwrapped

		remainder := strings.ReplaceAll(joinedArgs, unwrapped, "")
		remainder = strings.TrimSpace(remainder)

		num, err := strconv.Atoi(remainder)
		if err == nil {
			depth = num
		}
	} else {
		last := args[len(args)-1]
		num, err := strconv.Atoi(last)
		if err == nil {
			depth = num

			remainder := strings.ReplaceAll(joinedArgs, last, "")
			remainder = strings.TrimSpace(remainder)

			rootDir = remainder
		} else {
			rootDir = joinedArgs
			depth = 1
		}
	}

	tree, err := utils.GenFileTree(rootDir, depth)
	if err != nil {
		ctx.ReplyMsg("Failed to generate tree - %v", err)
		return
	}

	ctx.ReplyMsg("```\n%s\n```", tree)
}

func (*TreeCommand) Name() string {
	return "tree"
}

func (*TreeCommand) Info() string {
	return "Generate a file tree from a specific directory."
}

type TreeCommand struct{}
