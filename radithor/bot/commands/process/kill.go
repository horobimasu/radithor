package commands_process

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"radithor/bot/discord"
	"radithor/funcs"
	"radithor/utils"
)

func kill(ctx *discord.CommandContext, args []string) {
	if len(args) < 1 {
		ctx.ReplyMsg("You need to provide a PID, file name, window text or class name.")
		return
	}

	toKill := strings.ToLower(args[0])

	pid, err := strconv.ParseUint(toKill, 10, 32)
	if err == nil || utils.HasFlag(args, "pid") {
		err = funcs.TerminateProc(uint32(pid))
		if err != nil {
			ctx.ReplyMsg("Failed to kill PID `%d` - %v", pid, err)
			return
		}

		ctx.ReplyMsg("Killed PID `%d`", pid)
		return
	}

	if strings.HasSuffix(toKill, ".exe") || utils.HasFlag(args, "path") || utils.HasFlag(args, "name") {
		var response strings.Builder
		response.WriteString("Killed:\n```\n")

		procs, err := utils.GetAllRunningProcs()
		if err != nil {
			ctx.ReplyMsg("Failed to get processes - %v", err)
			return
		}

		for _, proc := range procs {
			if strings.ToLower(proc.Name) != toKill {
				continue
			}

			err := funcs.TerminateProc(proc.Pid)
			if err != nil { // todo, make a new list
				ctx.ReplyMsg("Failed to kill `%s` (%d) - %v", proc.Name, proc.Pid, err)
				continue
			}

			fmt.Fprintf(&response, "[%d] %s\n", proc.Pid, proc.Name)

			if utils.HasFlag(args, "only1") {
				break
			}
		}

		response.WriteString("\n```")

		ctx.ReplyMsg(response.String())
		return
	}

	if utils.HasFlag(args, "visible") || utils.HasFlag(args, "desktop") || utils.HasFlag(args, "windows") {
		windows, err := utils.GetAllVisibleProcs()
		if err != nil {
			ctx.ReplyMsg("Failed to get processes - %v", err)
			return
		}

		var kills uint

		for _, proc := range windows {
			err = funcs.TerminateProc(proc.Info.Pid)
			if err != nil {
				continue
			}

			kills++
		}

		ctx.ReplyMsg("Killed %d windows!", kills)
		return
	}

	if utils.HasFlag(args, "class") || utils.HasFlag(args, "classname") {
		count, err := funcs.SendCloseMessageToWindowWithClassName(
			toKill,
			true,
			!utils.HasFlag(args, "casesensitive"),
		)

		if err != nil {
			ctx.ReplyMsg("Failed to windows with class name `%s` - %v", toKill, err)
			return
		}

		ctx.ReplyMsg("Killed %d windows with class name `%s`!", count, toKill)
		return
	}

	if utils.HasFlag(args, "text") || utils.HasFlag(args, "window") {
		var response strings.Builder
		response.WriteString("Killed:\n```\n")

		procs, err := utils.GetAllRunningProcs()
		if err != nil {
			ctx.ReplyMsg("Failed to get processes - %v", err)
			return
		}

		for _, proc := range procs {
			titles, err := utils.GetWindowTitlesFromPid(proc.Pid, true)
			if err != nil {
				continue
			}

			if !slices.Contains(titles, toKill) {
				continue
			}

			err = funcs.TerminateProc(proc.Pid)
			if err != nil {
				ctx.ReplyMsg("Failed to kill `%s` [%s] (%d) - %v", proc.Name, toKill, proc.Pid, err)
				continue
			}

			fmt.Fprintf(&response, "[%d] %s [%s]\n", proc.Pid, proc.Name, toKill)
		}

		response.WriteString("\n```")

		ctx.ReplyMsg(response.String())
		return
	}

	if utils.HasFlags(args, []string{"scr", "screensaver"}) {
		procs, err := utils.GetAllRunningProcs()
		if err != nil {
			ctx.ReplyMsg("Failed to get processes - %v", err)
			return
		}

		for _, proc := range procs {
			path, err := utils.GetProcFullPathFromPid(proc.Pid)
			if err != nil {
				continue
			}

			path = strings.ToLower(path)
			if !strings.HasSuffix(path, ".scr") {
				continue
			}

			err = funcs.TerminateProc(proc.Pid)
			if err != nil {
				continue
			}

			ctx.ReplyMsg("Killed `[%d] %s (%s)`", proc.Pid, proc.Name, path)
			return // im like 98% sure only 1 can run at a time
		}

		ctx.ReplyMsg("Failed to find any screensavers.")
		return
	}

	ctx.ReplyMsg("If you want to kill based on window text or class name, you need to provide a flag: -text, -class")
}
