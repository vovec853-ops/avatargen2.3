package avatargen

import "fmt"

// Config holds all configuration for avatar generation.
type Config struct {
	Width       int
	Height      int
	FontSize    float64
	OutputPath  string
	OutputName  string
	MaxTextSize int
	FontPath    string
	ColorsPath  string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Width:       300,
		Height:      300,
		FontSize:    45,
		OutputPath:  "./output",
		OutputName:  "avatar.png",
		MaxTextSize: 1,
		FontPath:    "",
		ColorsPath:  "",
	}
}

// Validate checks that all config fields have valid values.
func (c Config) Validate() error {
	if c.Width <= 0 {
		return fmt.Errorf("width must be > 0, got %d", c.Width)
	}
	if c.Height <= 0 {
		return fmt.Errorf("height must be > 0, got %d", c.Height)
	}
	if c.FontSize <= 0 {
		return fmt.Errorf("font size must be > 0, got %f", c.FontSize)
	}
	if c.MaxTextSize <= 0 {
		return fmt.Errorf("max text size must be > 0, got %d", c.MaxTextSize)
	}
	if c.OutputPath == "" {
		return fmt.Errorf("output path cannot be empty")
	}
	if c.OutputName == "" {
		return fmt.Errorf("output name cannot be empty")
	}
	return nil
}
