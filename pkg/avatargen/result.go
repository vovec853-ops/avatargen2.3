package avatargen

// Result holds the output of a single Generate call.
// It is returned atomically, so concurrent callers get their own color.
type Result struct {
	FilePath string
	HexColor string
}
