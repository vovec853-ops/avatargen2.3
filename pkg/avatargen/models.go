package avatargen

// Color represents a color entry from the JSON configuration.
type Color struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
	R    string `json:"r"`
	G    string `json:"g"`
	B    string `json:"b"`
}
