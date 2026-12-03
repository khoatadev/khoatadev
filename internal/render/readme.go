package render

import (
	"fmt"
	"strings"

	"github.com/khoatadev/khoatadev/internal/config"
)

// README renders the deterministic profile README.md.
func README(cfg *config.ProfileConfig) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<div align=\"center\">\n\n")
	fmt.Fprintf(&b, "![%s banner](assets/banner.svg)\n\n", cfg.Username)
	fmt.Fprintf(&b, "![%s neofetch](assets/neofetch.svg)\n\n", cfg.Username)
	fmt.Fprintf(&b, "![%s contribution snake](assets/snake.svg)\n\n", cfg.Username)
	fmt.Fprintf(&b, "</div>\n")
	return b.String()
}

// WriteREADME renders the README and writes it atomically to path.
func WriteREADME(path string, cfg *config.ProfileConfig) error {
	return writeFileAtomic(path, []byte(README(cfg)))
}
