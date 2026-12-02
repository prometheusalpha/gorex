package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"gorex/internal/rex"
)

// bgImage is the window's background image, decoded once from
// prefs.BackgroundImage; nil without one or when it does not load.
var bgImage *ui.Bitmap

const defaultBgOpacity = 0.5

// cardOverImage scales the panes' alpha over a background image.
const cardOverImage = 0.8

// imagePath makes a path from settings.json absolute: ~ is the home folder,
// and a relative path is from the folder settings.json is in.
func imagePath(p string) string {
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	if !filepath.IsAbs(p) {
		return filepath.Join(rex.Dir(), p)
	}
	return p
}

func loadImage(path string) (*ui.Bitmap, error) {
	b, err := os.ReadFile(imagePath(path))
	if err != nil {
		return nil, fmt.Errorf("background image: %w", err)
	}
	img, err := ui.DecodeBitmap(b)
	if err != nil {
		return nil, fmt.Errorf("background image %s: %w", path, err)
	}
	return img, nil
}

func bgFit() ui.Fit {
	switch prefs.BackgroundImageFit {
	case "contain":
		return ui.Contain
	case "stretch":
		return ui.FillBox
	}
	return ui.Cover
}

// chooseBackground asks for an image and makes it the background. It is
// decoded before the window changes, off the main thread: a photo takes a
// moment.
func (a *App) chooseBackground() {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  win,
			Message: "Choose an image to show behind the panes.",
			Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "bmp"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		img, err := loadImage(paths[0])
		if err != nil {
			mygo.Dialog.Error("GoRex could not show the image", err.Error())
			return
		}
		a.do(func() {
			prefs.BackgroundImage, bgImage = paths[0], img
			saveSetting("backgroundImage", paths[0])
		})
	}()
}

func (a *App) removeBackground() {
	prefs.BackgroundImage, bgImage = "", nil
	saveSetting("backgroundImage", "")
}
