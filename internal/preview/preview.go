// Package preview provides file preview and rendering capabilities.
package preview

// Renderer renders file contents for display in the TUI.
type Renderer struct {
	width  int
	height int
}

// NewRenderer creates a renderer with the given viewport size.
func NewRenderer(width, height int) *Renderer {
	return &Renderer{width: width, height: height}
}

// Preview returns a rendered preview of the file at path.
func (r *Renderer) Preview(path string) (string, error) {
	// TODO: implement — text, markdown, images, syntax highlight
	return "", nil
}

// CanPreview returns true if the file type is supported.
func CanPreview(path string) bool {
	// TODO: implement
	return false
}
