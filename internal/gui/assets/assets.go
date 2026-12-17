// Package assets provides the images and the window icon embedded in the
// GUI binary.
package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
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

// TitleFont loads the title font and returns the TextFaceSource ready to use.
// The loaded title font is gobold.
func TitleFont() (*text.GoTextFaceSource, error) {
	txtSrc, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return nil, fmt.Errorf("assets: load title font: %w", err)
	}
	return txtSrc, nil
}

// Font loads the font and returns the TextFaceSource ready to use.
// The loaded font is goregular.
func Font() (*text.GoTextFaceSource, error) {
	txtSrc, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("assets: load font: %w", err)
	}
	return txtSrc, nil
}
