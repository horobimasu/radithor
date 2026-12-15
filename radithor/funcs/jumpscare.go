package funcs

import (
	"runtime"
	"syscall"
	"unsafe"

	"radithor/store"

	"github.com/horobimasu/gotils"
	"github.com/horobimasu/windowsx"
	"golang.org/x/sys/windows"
)

var jumpscareWindow uintptr

func ShowJumpscareWindow(imagePath string) error {
	imagePath = gotils.ExpandPath(imagePath)

	ClearJumpscareWindow()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var token uintptr

	err := windowsx.GdiplusStartup(&token, &windowsx.GdiplusStartupInput{Version: 1}, nil)
	if err != nil {
		return err
	}

	defer windowsx.GdiplusShutdown(token)

	img, err := windowsx.GdipLoadImageFromFile(windows.StringToUTF16Ptr(imagePath))
	if err != nil {
		return err
	}

	defer windowsx.GdipDisposeImage(img)

	width, err := windowsx.GdipGetImageWidth(img)
	if err != nil {
		return err
	}

	height, err := windowsx.GdipGetImageHeight(img)
	if err != nil {
		return err
	}

	err = windowsx.SetProcessDPIAware()
	if err != nil {
		return err
	}

	screenWidth := windowsx.GetSystemMetrics(windowsx.SM_CXSCREEN)
	screenHeight := windowsx.GetSystemMetrics(windowsx.SM_CYSCREEN)

	context, err := windowsx.GetDc(0)
	if err != nil {
		return err
	}

	defer windowsx.ReleaseDc(0, context)

	memContext, err := windowsx.CreateCompatibleDc(context)
	if err != nil {
		return err
	}

	defer windowsx.DeleteDc(memContext)

	header := windowsx.BitmapInfoHeader{
		Size:     uint32(unsafe.Sizeof(windowsx.BitmapInfoHeader{})),
		Width:    screenWidth,
		Height:   -screenHeight,
		Planes:   1,
		BitCount: 32,
	}

	var bits unsafe.Pointer

	section, err := windowsx.CreateDibSection(memContext, &header, 0, &bits, 0, 0)
	if err != nil {
		return err
	}

	if section == 0 || bits == nil {
		return err
	}

	defer windowsx.DeleteObject(section)

	windowsx.SelectObject(memContext, section)

	grapics, err := windowsx.GdipCreateFromHdc(memContext)
	if err != nil {
		return err
	}

	err = windowsx.GdipSetInterpolationMode(grapics, windowsx.INTERPOLATION_MODE_HIGH_QUALITY_BICUBIC)
	if err != nil {
		return err
	}

	err = windowsx.GdipGraphicsClear(grapics, windowsx.RGB(255, 255, 255))
	if err != nil {
		return err
	}

	scaleX := float64(screenWidth) / float64(width)
	scaleY := float64(screenHeight) / float64(height)

	if scaleY < scaleX {
		scaleX = scaleY
	}

	w := int32(float64(width) * scaleX)
	h := int32(float64(height) * scaleX)

	err = windowsx.GdipDrawImageRect(
		grapics,
		img,
		(screenWidth-w)/2,
		(screenHeight-h)/2,
		w,
		h,
	)

	if err != nil {
		return err
	}

	err = windowsx.GdipDeleteGraphics(grapics)
	if err != nil {
		return err
	}

	var instance windows.Handle

	err = windows.GetModuleHandleEx(0, nil, &instance)
	if err != nil {
		return err
	}

	className := gotils.GenRandomString(9, gotils.CHARSET_ALPHABETIC)
	classNamePtr := windows.StringToUTF16Ptr(className)

	class := windowsx.WindowClassEx{
		Instance:  uintptr(instance),
		ClassName: classNamePtr,
		WndProc: syscall.NewCallback(func(
			handle uintptr,
			message uint32,
			wParam uintptr,
			lParam uintptr,
		) uintptr {
			switch message {
			case windowsx.WM_KEYDOWN:
				if !store.DEBUG_MODE_ENABLED {
					break
				}

				if wParam != windowsx.VK_ESCAPE {
					break
				}

				windowsx.DestroyWindow(handle)
				return 0

			case windowsx.WM_DESTROY:
				jumpscareWindow = 0
				windowsx.PostQuitMessage(0)
				return 0
			}

			return windowsx.DefWindowProc(handle, message, wParam, lParam)
		}),
	}

	_, err = windowsx.RegisterClassEx(&class)
	if err != nil {
		return err
	}

	handle, err := windowsx.CreateWindowEx(
		windowsx.WS_EX_LAYERED|windowsx.WS_EX_TOPMOST|windowsx.WS_EX_TOOLWINDOW,
		classNamePtr,
		nil,
		windowsx.WS_POPUP,
		0,
		0,
		screenWidth,
		screenHeight,
		0,
		0,
		uintptr(instance),
		0,
	)

	if err != nil {
		return err
	}

	err = windowsx.UpdateLayeredWindow(
		handle,
		context,
		&windowsx.Point{0, 0},
		&windowsx.Size{screenWidth, screenHeight},
		memContext,
		&windowsx.Point{0, 0},
		0,
		&windowsx.BlendFunction{
			BlendOp:             windowsx.AC_SRC_OVER,
			SourceConstantAlpha: 255,
			AlphaFormat:         windowsx.AC_SRC_ALPHA,
		},
		windowsx.ULW_ALPHA,
	)

	if err != nil {
		return err
	}

	windowsx.SetWindowDisplayAffinity(handle, windowsx.WDA_EXCLUDEFROMCAPTURE)
	windowsx.SetForegroundWindow(handle)
	windowsx.ShowWindow(handle, windows.SW_SHOW)

	jumpscareWindow = handle

	var message windowsx.Msg

	for {
		msg, err := windowsx.GetMessage(&message, 0, 0, 0)
		if err != nil && msg <= 0 {
			break
		}

		windowsx.TranslateMessage(&message)
		windowsx.DispatchMessageW(&message)
	}

	return nil
}

func ClearJumpscareWindow() {
	if jumpscareWindow == 0 {
		return
	}

	windowsx.PostMessage(jumpscareWindow, windowsx.WM_CLOSE, 0, 0)
}
