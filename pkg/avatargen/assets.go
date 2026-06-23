package avatargen

import (
	"embed"
)

//go:embed assets/font.ttf
var DefaultFont []byte

//go:embed assets/colors.json
var DefaultColors []byte
