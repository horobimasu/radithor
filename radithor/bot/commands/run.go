package commands

import (
	"bytes"
	"fmt"
	"strings"

	"radithor/bot/discord"
	"radithor/store"
	"radithor/utils"

	"github.com/horobimasu/gotils"
)

func (*RunCommand) Exec(ctx *discord.CommandContext, args []string) {
	if len(args) < 1 {
		ctx.ReplyMsg("You need to provide a program to run.")
		return
	}

	var program string
	var arguments []string

	if strings.HasPrefix(args[0], "\"") {
		wrapped, remainder := utils.UnwrapFirstQuotes(args)
		if wrapped == "" {
			ctx.ReplyMsg("Invalid program provided.")
			return
		}

		program = wrapped
		arguments = utils.ParseArgs(strings.Fields(remainder))
	} else {
		program = args[0]
		arguments = utils.ParseArgs(args[1:])
	}

	program = gotils.ExpandPath(program)

	switch strings.ToLower(program) {
	case "cmd":
		if len(arguments) == 0 {
			ctx.ReplyMsg("You need to provide 1 or more arguments to execute this program.")
			return
		}

		arguments = append([]string{"/c"}, arguments...)

	case "powershell", "ps", "ps1":
		if len(arguments) == 0 {
			ctx.ReplyMsg("You need to provide 1 or more arguments to execute this program.")
			return
		}

		program = "powershell"
		arguments = append([]string{"-c"}, arguments...)
	}

	cmd := gotils.StartProgram(program, arguments...)
	cmd.Dir = store.ExecDir

	var output bytes.Buffer
	cmd.Stdout = &output

	var error bytes.Buffer
	cmd.Stderr = &error

	err := cmd.Run()
	if err != nil {
		ctx.ReplyMsg("Failed to run - %v\n```%s\n```", err, error.String())
		return
	}

	var response strings.Builder

	if output.Len() > 0 {
		fmt.Fprintf(&response, "Output:\n```\n%s```\n", output.String())
	}

	if error.Len() > 0 {
		fmt.Fprintf(&response, "Error:\n```\n%s```", error.String())
	}

	if response.Len() == 0 {
		response.WriteString("No output.")
	}

	ctx.ReplyMsg(response.String())
}

func (*RunCommand) Name() string {
	return "run, exec"
}

func (*RunCommand) Info() string {
	return "Run programs with arguments."
}

type RunCommand struct{}
