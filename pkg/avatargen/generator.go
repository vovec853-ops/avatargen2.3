package avatargen

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Generator creates avatar images from email addresses.
// It is safe for concurrent use after construction via New.
type Generator struct {
	config   Config
	colors   []Color
	fontFace font.Face
	rng      *rand.Rand
}

// New creates a Generator with resources loaded once.
// It reads colors.json and the font file, parses the font,
// and creates a reusable font.Face. Any I/O or parse error
// is returned immediately so callers fail fast.
func New(cfg Config) (*Generator, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	colors, err := loadColors(cfg.ColorsPath)
	if err != nil {
		return nil, fmt.Errorf("load colors: %w", err)
	}

	fontBytes, err := os.ReadFile(cfg.FontPath)
	if err != nil {
		return nil, fmt.Errorf("read font: %w", err)
	}

	ft, err := opentype.Parse(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("parse font: %w", err)
	}

	face, err := opentype.NewFace(ft, &opentype.FaceOptions{
		Size:    cfg.FontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, fmt.Errorf("create font face: %w", err)
	}

	return &Generator{
		config:   cfg,
		colors:   colors,
		fontFace: face,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}, nil
}

// Generate creates an avatar PNG for the given email.
// It returns a Result containing the output path and the hex color used.
// The method is safe for concurrent use.
func (g *Generator) Generate(email string) (*Result, error) {
	if strings.TrimSpace(email) == "" {
		return nil, fmt.Errorf("email is empty")
	}

	selected := g.colors[g.rng.Intn(len(g.colors))]

	r, err := strconv.Atoi(selected.R)
	if err != nil {
		return nil, fmt.Errorf("invalid R value %q in color %q: %w", selected.R, selected.Name, err)
	}
	gr, err := strconv.Atoi(selected.G)
	if err != nil {
		return nil, fmt.Errorf("invalid G value %q in color %q: %w", selected.G, selected.Name, err)
	}
	b, err := strconv.Atoi(selected.B)
	if err != nil {
		return nil, fmt.Errorf("invalid B value %q in color %q: %w", selected.B, selected.Name, err)
	}

	bg := color.RGBA{
		R: uint8(r),
		G: uint8(gr),
		B: uint8(b),
		A: 255,
	}

	img := image.NewRGBA(image.Rect(0, 0, g.config.Width, g.config.Height))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)

	fontColor := getContrastColor(r, gr, b)

	// Use first letter of email instead of truncated email
	text := GetAvatarLetter(email)

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(fontColor),
		Face: g.fontFace,
	}

	textWidth := d.MeasureString(text).Round()

	// Correct vertical centering using font metrics.
	metrics := g.fontFace.Metrics()
	ascent := metrics.Ascent.Ceil()
	descent := metrics.Descent.Ceil()
	textHeight := ascent + descent

	d.Dot = fixed.Point26_6{
		X: fixed.I((g.config.Width - textWidth) / 2),
		Y: fixed.I((g.config.Height-textHeight)/2 + ascent),
	}

	d.DrawString(text)

	filePath := filepath.Join(g.config.OutputPath, g.config.OutputName)

	if err := os.MkdirAll(g.config.OutputPath, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("create output file: %w", err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}

	return &Result{
		FilePath: filePath,
		HexColor: selected.Hex,
	}, nil
}

// GetAvatarLetter returns the first letter of an email, uppercased.
// Returns empty string for empty input.
func GetAvatarLetter(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return ""
	}
	runes := []rune(email)
	return strings.ToUpper(string(runes[0]))
}

// loadColors reads and unmarshals the colors JSON file.
func loadColors(path string) ([]Color, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var colors []Color
	if err := json.Unmarshal(data, &colors); err != nil {
		return nil, err
	}

	return colors, nil
}

// truncateText truncates text to max runes, appending "..." if truncated.
// Kept for backward compatibility; Generate now uses GetAvatarLetter instead.
func truncateText(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "..."
}

// getContrastColor returns black or white depending on background brightness.
func getContrastColor(r, g, b int) color.Color {
	brightness := (r*299 + g*587 + b*114) / 1000
	if brightness > 125 {
		return color.Black
	}
	return color.White
}
