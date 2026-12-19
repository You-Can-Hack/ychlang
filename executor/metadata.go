package executor

import (
	"fmt"
	"io"
	"strings"

	"github.com/You-Can-Hack/ychlang/parser"
)

func (e *Executor) printMetadata(meta *parser.Metadata) error {
	if meta == nil {
		return nil
	}

	var builder strings.Builder
	if meta.Name != "" {
		fmt.Fprintf(&builder, "name: %s\n", meta.Name)
	}
	if meta.Author != "" {
		fmt.Fprintf(&builder, "author: %s\n", meta.Author)
	}
	if builder.Len() == 0 {
		return nil
	}

	if _, err := io.WriteString(e.opts.Stdout, builder.String()); err != nil {
		return fmt.Errorf("imprimir metadata: %w", err)
	}
	return nil
}
