// Package assets provides the images and the window icon embedded in the
// GUI binary.
package assets

import (
	"embed"
	"fmt"
	"image"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

//go:embed icon.png images
var files embed.FS

// Image loads the embedded PNG file at path, relative to this package's
// directory: "icon.png" for the window icon, "images/<name>.png" for the
// game images. It returns the image ready to draw with Ebitengine and the
// decoded image (for ebiten.SetWindowIcon).
//
// Image decodes the file on every call: load each image once at startup,
// never from Draw.
func Image(path string) (*ebiten.Image, image.Image, error) {
	eImg, img, err := ebitenutil.NewImageFromFileSystem(files, path)
	if err != nil {
		return nil, nil, fmt.Errorf("assets: load %s: %w", path, err)
	}

	return eImg, img, nil
}
