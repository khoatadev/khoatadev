package render

import (
	"fmt"
	"strings"

	"github.com/khoatadev/khoatadev/internal/config"
)

// README renders the deterministic profile README.md.
func README(cfg *config.ProfileConfig) string {
	var b strings.Builder
	fmt.Fprintf(&b, "![%s dashboard](assets/dashboard.svg)\n\n", cfg.Username)
	fmt.Fprintf(&b, "![%s spec sheet](assets/sheet.svg)\n\n", cfg.Username)
	fmt.Fprintf(&b, "![%s activity](assets/activity.svg)\n", cfg.Username)
	return b.String()
}

// WriteREADME renders the README and writes it atomically to path.
func WriteREADME(path string, cfg *config.ProfileConfig) error {
	return writeFileAtomic(path, []byte(README(cfg)))
}
