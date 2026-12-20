package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Renderer struct {
	Stdout io.Writer
	Stderr io.Writer
	JSON   bool
	Pretty bool
}

func NewRenderer(stdout, stderr io.Writer, jsonMode, pretty bool) *Renderer {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	return &Renderer{
		Stdout: stdout,
		Stderr: stderr,
		JSON:   jsonMode,
		Pretty: pretty,
	}
}

func (r *Renderer) RenderSuccess(env *Envelope) {
	if r.JSON {
		r.encode(env)
	}
}

func (r *Renderer) RenderError(env *ErrorEnvelope) {
	if r.JSON {
		r.encode(env)
		return
	}
	fmt.Fprintf(r.Stderr, "Error: %s\n", env.Error.Message)
}

func (r *Renderer) PrintDiagnostic(msg string) {
	fmt.Fprintln(r.Stderr, msg)
}

func (r *Renderer) encode(v any) {
	encoder := json.NewEncoder(r.Stdout)
	if r.Pretty {
		encoder.SetIndent("", "  ")
	}
	_ = encoder.Encode(v)
}
