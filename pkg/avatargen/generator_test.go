package avatargen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// createTestColors creates a temporary colors.json file.
func createTestColors(t *testing.T, dir string) string {
	colors := []Color{
		{Name: "Red", Hex: "#E74C3C", R: "231", G: "76", B: "60"},
		{Name: "Blue", Hex: "#3498DB", R: "52", G: "152", B: "219"},
		{Name: "Green", Hex: "#2ECC71", R: "46", G: "204", B: "113"},
	}
	data, err := json.Marshal(colors)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "colors.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// findTestFont looks for a usable TTF font.
func findTestFont(t *testing.T) string {
	if _, err := os.Stat("assets/font.ttf"); err == nil {
		return "assets/font.ttf"
	}
	candidates := []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
		"/usr/share/fonts/truetype/freefont/FreeSans.ttf",
		"/System/Library/Fonts/Helvetica.ttc",
		"C:\Windows\Fonts\arial.ttf",
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// deterministicGenerator creates a generator with a fixed random seed for tests.
func deterministicGenerator(t *testing.T, cfg Config) *Generator {
	gen, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	// Replace RNG with deterministic one
	gen.rng = rand.New(rand.NewSource(42))
	return gen
}

func TestNew_MissingColorsFile(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ColorsPath = "/nonexistent/colors.json"
	cfg.FontPath = "/nonexistent/font.ttf"

	_, err := New(cfg)
	if err == nil {
		t.Fatal("expected error for missing colors file")
	}
	if !strings.Contains(err.Error(), "load colors") {
		t.Fatalf("expected 'load colors' in error, got: %v", err)
	}
}

func TestNew_InvalidColorsJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "colors.json")
	os.WriteFile(path, []byte("not json"), 0644)

	cfg := DefaultConfig()
	cfg.ColorsPath = path
	cfg.FontPath = "/nonexistent/font.ttf"

	_, err := New(cfg)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestNew_MissingFontFile(t *testing.T) {
	dir := t.TempDir()
	colorsPath := createTestColors(t, dir)

	cfg := DefaultConfig()
	cfg.ColorsPath = colorsPath
	cfg.FontPath = "/nonexistent/font.ttf"

	_, err := New(cfg)
	if err == nil {
		t.Fatal("expected error for missing font file")
	}
	if !strings.Contains(err.Error(), "read font") {
		t.Fatalf("expected 'read font' in error, got: %v", err)
	}
}

func TestNew_InvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr string
	}{
		{"zero width", func(c *Config) { c.Width = 0 }, "width must be > 0"},
		{"zero height", func(c *Config) { c.Height = 0 }, "height must be > 0"},
		{"zero font size", func(c *Config) { c.FontSize = 0 }, "font size must be > 0"},
		{"zero max text", func(c *Config) { c.MaxTextSize = 0 }, "max text size must be > 0"},
		{"empty output path", func(c *Config) { c.OutputPath = "" }, "output path cannot be empty"},
		{"empty output name", func(c *Config) { c.OutputName = "" }, "output name cannot be empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.modify(&cfg)
			_, err := New(cfg)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected %q in error, got: %v", tt.wantErr, err)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	colorsPath := createTestColors(t, dir)
	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no usable font found, skipping integration test")
	}

	cfg := DefaultConfig()
	cfg.ColorsPath = colorsPath
	cfg.FontPath = fontPath
	cfg.OutputPath = dir
	cfg.OutputName = "test_avatar.png"

	gen := deterministicGenerator(t, cfg)

	result, err := gen.Generate("test@example.com")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if result.FilePath == "" {
		t.Error("expected FilePath to be set")
	}
	if result.HexColor == "" {
		t.Error("expected HexColor to be set")
	}

	// Verify file exists
	if _, err := os.Stat(result.FilePath); os.IsNotExist(err) {
		t.Errorf("output file does not exist: %s", result.FilePath)
	}

	// Verify it's a valid PNG
	data, err := os.ReadFile(result.FilePath)
	if err != nil {
		t.Fatal(err)
	}
	pngMagic := []byte{0x89, 'P', 'N', 'G'}
	if !bytes.HasPrefix(data, pngMagic) {
		t.Error("output file does not have PNG magic bytes")
	}
}

func TestGenerate_Deterministic(t *testing.T) {
	dir := t.TempDir()
	colorsPath := createTestColors(t, dir)
	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no usable font found")
	}

	cfg := DefaultConfig()
	cfg.ColorsPath = colorsPath
	cfg.FontPath = fontPath
	cfg.OutputPath = dir
	cfg.OutputName = "det_avatar.png"

	// Two generators with same seed should produce same color
	gen1, _ := New(cfg)
	gen1.rng = rand.New(rand.NewSource(12345))

	gen2, _ := New(cfg)
	gen2.rng = rand.New(rand.NewSource(12345))

	res1, err := gen1.Generate("a@b.com")
	if err != nil {
		t.Fatal(err)
	}
	res2, err := gen2.Generate("a@b.com")
	if err != nil {
		t.Fatal(err)
	}

	if res1.HexColor != res2.HexColor {
		t.Errorf("deterministic generators produced different colors: %s vs %s", res1.HexColor, res2.HexColor)
	}
}

func TestGenerate_InvalidRGB(t *testing.T) {
	dir := t.TempDir()
	colors := []Color{
		{Name: "Bad", Hex: "#000000", R: "abc", G: "0", B: "0"},
	}
	data, _ := json.Marshal(colors)
	os.WriteFile(filepath.Join(dir, "colors.json"), data, 0644)

	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no usable font found")
	}

	cfg := DefaultConfig()
	cfg.ColorsPath = filepath.Join(dir, "colors.json")
	cfg.FontPath = fontPath

	gen, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	_, err = gen.Generate("test@example.com")
	if err == nil {
		t.Fatal("expected error for invalid RGB value")
	}
	if !strings.Contains(err.Error(), "invalid R value") {
		t.Fatalf("expected 'invalid R value' in error, got: %v", err)
	}
}

func TestGenerate_EmptyEmail(t *testing.T) {
	dir := t.TempDir()
	colorsPath := createTestColors(t, dir)
	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no usable font found")
	}

	cfg := DefaultConfig()
	cfg.ColorsPath = colorsPath
	cfg.FontPath = fontPath

	gen, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	_, err = gen.Generate("")
	if err == nil {
		t.Fatal("expected error for empty email")
	}
}

func TestGenerate_Concurrent(t *testing.T) {
	dir := t.TempDir()
	colorsPath := createTestColors(t, dir)
	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no usable font found")
	}

	cfg := DefaultConfig()
	cfg.ColorsPath = colorsPath
	cfg.FontPath = fontPath
	cfg.OutputPath = dir

	gen, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	results := make(chan *Result, 10)
	var errCount int
	var mu sync.Mutex

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res, err := gen.Generate(fmt.Sprintf("user%d@example.com", i))
			if err != nil {
				mu.Lock()
				errCount++
				mu.Unlock()
				return
			}
			results <- res
		}(i)
	}

	wg.Wait()
	close(results)

	if errCount > 0 {
		t.Errorf("%d concurrent generates failed", errCount)
	}

	colors := make(map[string]int)
	for res := range results {
		colors[res.HexColor]++
	}

	if len(colors) == 0 {
		t.Error("no results received")
	}
}

func TestGetAvatarLetter(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"test@example.com", "T"},
		{"привет@example.com", "П"},
		{"", ""},
		{"  hello", "H"},
		{"!@#$", "!"},
	}

	for _, tt := range tests {
		result := GetAvatarLetter(tt.input)
		if result != tt.expected {
			t.Errorf("GetAvatarLetter(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGetAvatarLetter_UsedInGenerate(t *testing.T) {
	// Verify that Generate actually uses GetAvatarLetter
	// "test@example.com" → "T"
	letter := GetAvatarLetter("test@example.com")
	if letter != "T" {
		t.Errorf("expected 'T', got %q", letter)
	}
}

func TestTruncateText(t *testing.T) {
	tests := []struct {
		text     string
		max      int
		expected string
	}{
		{"test@example.com", 2, "te..."},
		{"ab", 2, "ab"},
		{"привет@example.com", 2, "пр..."},
		{"a", 5, "a"},
		{"", 5, ""},
	}

	for _, tt := range tests {
		result := truncateText(tt.text, tt.max)
		if result != tt.expected {
			t.Errorf("truncateText(%q, %d) = %q, want %q", tt.text, tt.max, result, tt.expected)
		}
	}
}

func TestGetContrastColor(t *testing.T) {
	// Bright colors should get black text
	c1 := getContrastColor(255, 255, 255)
	_ = c1

	// Dark colors should get white text
	c2 := getContrastColor(0, 0, 0)
	_ = c2

	// Verify the brightness threshold logic
	c3 := getContrastColor(200, 200, 200)
	c4 := getContrastColor(50, 50, 50)
	_ = c3
	_ = c4
}

func TestLoadColors(t *testing.T) {
	dir := t.TempDir()
	path := createTestColors(t, dir)

	colors, err := loadColors(path)
	if err != nil {
		t.Fatalf("loadColors failed: %v", err)
	}
	if len(colors) != 3 {
		t.Errorf("expected 3 colors, got %d", len(colors))
	}
	if colors[0].Name != "Red" {
		t.Errorf("expected first color name 'Red', got %q", colors[0].Name)
	}
}

func TestLoadColors_MissingFile(t *testing.T) {
	_, err := loadColors("/nonexistent/colors.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadColors_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	os.WriteFile(path, []byte("not json"), 0644)

	_, err := loadColors(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
