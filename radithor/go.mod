module radithor

go 1.27.3

require (
	github.com/bwmarrin/discordgo v0.29.0
	github.com/horobimasu/gotils v0.0.0-20261215063439-4206c64fb407
	github.com/horobimasu/winboard v0.0.0-20261124093734-64c0ed861152
	github.com/horobimasu/wincam v0.0.0-20261124093451-78edcf253df4
	github.com/horobimasu/windowsx v0.0.0-20261230102802-95a523c8ec4e
	github.com/vcaesar/audio-go v0.10.0
	golang.org/x/sys v0.49.0
	shared v0.0.0
)

require (
	github.com/gorilla/websocket v1.4.2 // indirect
	golang.org/x/crypto v0.0.0-20210421170649-83a5a9bb288b // indirect
)

replace shared => ../shared
