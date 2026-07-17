// Package sixel provides image rendering via Sixel, Kitty, and chafa protocols.
package sixel

// Renderer renders images in the terminal.
type Renderer struct {
	backend string // "sixel", "kitty", "chafa"
	width   int
	height  int
}

// NewRenderer creates a renderer with the specified backend.
func NewRenderer(backend string, width, height int) *Renderer {
	return &Renderer{backend: backend, width: width, height: height}
}

// Render renders an image file to terminal output.
func (r *Renderer) Render(path string) (string, error) {
	// TODO: implement sixel/kitty/chafa rendering
	return "", nil
}

// DetectBackend returns the best available image rendering backend.
func DetectBackend() string {
	// TODO: check for sixel support, kitty protocol, or chafa
	return "chafa"
}
