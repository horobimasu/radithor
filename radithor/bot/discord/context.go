package discord

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const _MAX_MSG_LEN = 1990

type CommandContext struct {
	Session     *discordgo.Session
	Message     *discordgo.MessageCreate
	ChannelID   string
	Content     string
	Attachments []*discordgo.MessageAttachment
	Author      *discordgo.User
}

func (ctx *CommandContext) GetReferenceMsg() *discordgo.Message {
	return ctx.Message.ReferencedMessage
}

func (ctx *CommandContext) ReplyMsg(text string, args ...any) (*discordgo.Message, error) {
	theText := fmt.Sprintf(text, args...)
	if len(theText) > _MAX_MSG_LEN {
		theText = strings.TrimPrefix(theText, "```")
		theText = strings.TrimSuffix(theText, "```")

		return ctx.SendComplexMsg(&discordgo.MessageSend{
			Reference: ctx.Message.Reference(),
			Files: []*discordgo.File{{
				Name:        "file.txt",
				ContentType: "text/plain",
				Reader:      bytes.NewReader([]byte(theText)),
			}},
		})
	}

	return ctx.Session.ChannelMessageSendReply(ctx.ChannelID, theText, ctx.Message.Reference())
}

func (ctx *CommandContext) SendComplexMsg(data *discordgo.MessageSend) (*discordgo.Message, error) {
	return ctx.Session.ChannelMessageSendComplex(ctx.ChannelID, data)
}

func (ctx *CommandContext) DeleteMsg(id string) error {
	return ctx.Session.ChannelMessageDelete(ctx.ChannelID, id)
}

func (ctx *CommandContext) EditMsg(text string, id string) (*discordgo.Message, error) {
	return ctx.Session.ChannelMessageEdit(ctx.ChannelID, id, text)
}
