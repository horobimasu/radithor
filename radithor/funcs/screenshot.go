package funcs

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"unsafe"

	"github.com/horobimasu/windowsx"
	"github.com/kbinani/screenshot"
)

func CaptureScreen(index int, drawCursor bool) (*bytes.Buffer, error) {
	bounds := screenshot.GetDisplayBounds(index)

	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return nil, err
	}

	if drawCursor {
		err = drawCursorToImage(img, bounds.Min)
		if err != nil {
			fmt.Println(err)
			goto afterDrawCursor
		}
	}

afterDrawCursor:
	buffer := new(bytes.Buffer)

	err = png.Encode(buffer, img)
	if err != nil {
		return nil, err
	}

	return buffer, nil
}

func drawCursorToImage(img *image.RGBA, origin image.Point) error {
	err := windowsx.SetProcessDPIAware()
	if err != nil {
		return err
	}

	var cursor windowsx.CursorInfo

	err = windowsx.GetCursorInfo(&cursor)
	if err != nil {
		return err
	}

	if cursor.Flags&windowsx.CURSOR_SHOWING == 0 {
		return nil
	}

	var icon windowsx.IconInfo

	err = windowsx.GetIconInfo(cursor.Cursor, &icon)
	if err != nil {
		return err
	}

	if icon.Mask != 0 {
		defer windowsx.DeleteObject(icon.Mask)
	}

	if icon.Color != 0 {
		defer windowsx.DeleteObject(icon.Color)
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	context, err := windowsx.CreateCompatibleDc(0)
	if err != nil {
		return err
	}

	defer windowsx.DeleteDc(context)

	header := windowsx.BitmapInfoHeader{
		Size:     uint32(unsafe.Sizeof(windowsx.BitmapInfoHeader{})),
		Width:    int32(width),
		Height:   -int32(height),
		Planes:   1,
		BitCount: 32,
	}

	var bits unsafe.Pointer

	section, err := windowsx.CreateDibSection(context, &header, 0, &bits, 0, 0)
	if err != nil {
		return err
	}

	if section == 0 || bits == nil {
		return err
	}

	defer windowsx.DeleteObject(section)

	old, err := windowsx.SelectObject(context, section)
	if err != nil {
		return err
	}

	defer windowsx.SelectObject(context, old)

	pixel := unsafe.Slice((*byte)(bits), width*height*4)

	for i := 0; i < len(pixel); i += 4 {
		pixel[i] = img.Pix[i+2]
		pixel[i+1] = img.Pix[i+1]
		pixel[i+2] = img.Pix[i]
		pixel[i+3] = 255
	}

	x := int(cursor.ScreenPos.X) - int(icon.XHotspot) - origin.X
	y := int(cursor.ScreenPos.Y) - int(icon.YHotspot) - origin.Y

	err = windowsx.DrawIconEx(context, int32(x), int32(y), cursor.Cursor, 0, 0, 0, 0, windowsx.DI_NORMAL)
	if err != nil {
		return err
	}

	for i := 0; i < len(pixel); i += 4 {
		img.Pix[i] = pixel[i+2]
		img.Pix[i+1] = pixel[i+1]
		img.Pix[i+2] = pixel[i]
		img.Pix[i+3] = 255
	}

	return nil
}
