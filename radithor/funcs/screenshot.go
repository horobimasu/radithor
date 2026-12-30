package funcs

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"sync"
	"syscall"
	"unsafe"

	"github.com/horobimasu/windowsx"
)

var (
	cacheMonitors bool
	allMonitors   []image.Rectangle
)

var (
	enumDisplaysMutex sync.Mutex

	onEnumDisplayMonitors = syscall.NewCallback(func(
		monitor uintptr,
		_ uintptr,
		_ uintptr,
		_ uintptr,
	) uintptr {
		var info windowsx.MonitorInfo

		err := windowsx.GetMonitorInfo(monitor, &info)
		if err != nil {
			return 1
		}

		allMonitors = append(allMonitors, image.Rect(
			int(info.MonitorRect.Left),
			int(info.MonitorRect.Top),
			int(info.MonitorRect.Right),
			int(info.MonitorRect.Bottom),
		))

		return 1
	})
)

func CaptureScreen(index int, drawCursor bool) (*bytes.Buffer, error) {
	var screensaverRunning int32

	err := windowsx.SystemParametersInfo(
		windowsx.SPI_GETSCREENSAVERRUNNING,
		0,
		unsafe.Pointer(&screensaverRunning),
		0,
	)

	if err != nil {
		return nil, err
	}

	if screensaverRunning != 0 {
		return nil, errors.New("cannot capture screen while screensaver is running")
	}

	bounds, err := getDisplayBounds(index)
	if err != nil {
		return nil, err
	}

	img, err := captureRect(bounds, drawCursor)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer

	encoder := png.Encoder{CompressionLevel: png.BestSpeed}

	err = encoder.Encode(&buffer, img)
	if err != nil {
		return nil, err
	}

	return &buffer, nil
}

func SetDisplayMonitorsCached(cache bool) {
	enumDisplaysMutex.Lock()
	defer enumDisplaysMutex.Unlock()

	cacheMonitors = cache
}

func captureRect(rect image.Rectangle, drawCursor bool) (*image.RGBA, error) {
	width := rect.Dx()
	height := rect.Dy()

	device, err := windowsx.GetDc(0)
	if err != nil {
		return nil, err
	}

	defer windowsx.ReleaseDc(0, device)

	context, err := windowsx.CreateCompatibleDc(device)
	if err != nil {
		return nil, err
	}

	defer windowsx.DeleteDc(context)

	bitmap, err := windowsx.CreateCompatibleBitmap(device, int32(width), int32(height))
	if err != nil {
		return nil, err
	}

	defer windowsx.DeleteObject(bitmap)

	old, err := windowsx.SelectObject(context, bitmap)
	if err != nil {
		return nil, err
	}

	err = windowsx.BitBlt(
		context,
		0,
		0,
		int32(width),
		int32(height),
		device,
		int32(rect.Min.X),
		int32(rect.Min.Y),
		windowsx.SRCCOPY,
	)

	if err != nil {
		windowsx.SelectObject(context, old)
		return nil, err
	}

	if drawCursor {
		drawCursorToContext(context, rect.Min)
	}

	windowsx.SelectObject(context, old)

	header := windowsx.BitmapInfoHeader{
		Size:     uint32(unsafe.Sizeof(windowsx.BitmapInfoHeader{})),
		Width:    int32(width),
		Height:   -int32(height),
		Planes:   1,
		BitCount: 32,
	}

	img, err := createImage(image.Rect(0, 0, width, height))
	if err != nil {
		return nil, err
	}

	lines := windowsx.GetDiBits(
		device,
		bitmap,
		0,
		uint32(height),
		&img.Pix[0],
		(*windowsx.BitmapInfo)(unsafe.Pointer(&header)),
		windowsx.DIB_RGB_COLORS,
	)

	if lines == 0 {
		return nil, errors.New("failed to copy bitmap")
	}

	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
		img.Pix[i+3] = 255
	}

	return img, nil
}

func getDisplayBounds(index int) (image.Rectangle, error) {
	enumDisplaysMutex.Lock()
	defer enumDisplaysMutex.Unlock()

	if !cacheMonitors || len(allMonitors) == 0 {
		allMonitors = allMonitors[:0]

		err := windowsx.EnumDisplayMonitors(0, nil, onEnumDisplayMonitors, 0)
		if err != nil {
			return image.Rectangle{}, err
		}
	}

	if index < 0 || index >= len(allMonitors) {
		return image.Rectangle{}, errors.New("monitor index out of range")
	}

	return allMonitors[index], nil
}

func drawCursorToContext(context uintptr, origin image.Point) error {
	var cursor windowsx.CursorInfo

	err := windowsx.GetCursorInfo(&cursor)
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

	x := int(cursor.ScreenPos.X) - int(icon.XHotspot) - origin.X
	y := int(cursor.ScreenPos.Y) - int(icon.YHotspot) - origin.Y

	return windowsx.DrawIconEx(context, int32(x), int32(y), cursor.Cursor, 0, 0, 0, 0, windowsx.DI_NORMAL)
}

// from the original screenshot util i used
// github.com/kbinani/screenshot
func createImage(rect image.Rectangle) (img *image.RGBA, err error) { // i fucking dispise naming returns
	defer func() {
		recover := recover()
		if recover != nil {
			img = nil
			err = fmt.Errorf("%v", recover)
		}
	}()

	// image.NewRGBA may panic if rect is too large.
	img = image.NewRGBA(rect)
	return img, nil
}
