package commands

import (
	"bytes"
	"encoding/binary"
	"time"

	"radithor/bot/discord"
	"radithor/utils"

	"github.com/bwmarrin/discordgo"
	audiogo "github.com/vcaesar/audio-go"
)

const _BITS_PER_SAMPLE = 16

// todo, add flag to hide taskbar when recording
func (*MicrophoneCommand) Exec(ctx *discord.CommandContext, args []string) {
	var timeout int

	number, found := utils.FindNumber(args)
	if found {
		timeout = number
	} else {
		ctx.ReplyMsg("You need to provide a number as the recording duration.")
		return
	}

	audio, err := audiogo.InitContext(nil, audiogo.ContextConfig{}, nil)
	if err != nil {
		ctx.ReplyMsg("Failed to init audio context - %v", err)
		return
	}

	defer func() {
		audio.Uninit()
		audio.Free()
	}()

	config := audiogo.DefaultDeviceConfig(audiogo.Capture)
	config.Capture.Format = audiogo.FormatS16
	config.Capture.Channels = 1
	config.SampleRate = 44100

	var audioData []byte

	device, err := audiogo.InitDevice(audio.Context, config, audiogo.DeviceCallbacks{
		Data: func(_, input []byte, framecount uint32) {
			audioData = append(audioData, input...)
		},
	})

	if err != nil {
		ctx.ReplyMsg("Failed to init audio device - %v", err)
		return
	}

	defer device.Uninit()

	err = device.Start()
	if err != nil {
		ctx.ReplyMsg("Failed to start audio device - %v", err)
		return
	}

	msg, _ := ctx.ReplyMsg("Recording...")

	time.Sleep(time.Duration(timeout) * time.Second)

	err = device.Stop()
	if err != nil {
		ctx.DeleteMsg(msg.ID)
		ctx.ReplyMsg("Failed to stop audio device - %v", err)
		return
	}

	byteRate := config.SampleRate * config.Capture.Channels * _BITS_PER_SAMPLE / 8
	blockAlign := uint16(config.Capture.Channels * _BITS_PER_SAMPLE / 8)

	header := make([]byte, 44)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], 36+uint32(len(audioData)))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16)
	binary.LittleEndian.PutUint16(header[20:22], 1)
	binary.LittleEndian.PutUint16(header[22:24], uint16(config.Capture.Channels))
	binary.LittleEndian.PutUint32(header[24:28], config.SampleRate)
	binary.LittleEndian.PutUint32(header[28:32], byteRate)
	binary.LittleEndian.PutUint16(header[32:34], blockAlign)
	binary.LittleEndian.PutUint16(header[34:36], uint16(_BITS_PER_SAMPLE))
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], uint32(len(audioData)))

	recording := bytes.NewBuffer(make([]byte, 0, len(header)+len(audioData)))
	recording.Write(header)
	recording.Write(audioData)

	ctx.DeleteMsg(msg.ID)
	ctx.SendComplexMsg(&discordgo.MessageSend{
		Reference: ctx.Message.Reference(),
		Files: []*discordgo.File{{
			Name:   "mic.wav",
			Reader: recording,
		}},
	})
}

func (*MicrophoneCommand) Name() string {
	return "microphone, mic, mc"
}

func (*MicrophoneCommand) Info() string {
	return "Records through the microphone for a set time if its enabled."
}

type MicrophoneCommand struct{}
