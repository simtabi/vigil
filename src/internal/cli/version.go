package cli

import (
	"fmt"
	"runtime"

	"charm.land/lipgloss/v2"
	"github.com/simtabi/vigil/src/internal/brand"
	"github.com/simtabi/vigil/src/internal/cli/ui"
	"github.com/spf13/cobra"
)

// Build metadata, overridable via -ldflags "-X github.com/simtabi/vigil/src/internal/cli.version=...".
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	RunE: func(_ *cobra.Command, _ []string) error {
		if flagJSON {
			return printJSON(map[string]string{
				"version": version, "commit": commit, "date": date,
				"go": runtime.Version(), "platform": runtime.GOOS + "/" + runtime.GOARCH,
			})
		}
		// lipgloss v2 styles are not downsampled by Render; its Println writes
		// through a colorprofile writer that fits them to the terminal.
		lipgloss.Println(brand.Banner(version, commit, date, ui.ColorEnabled()))
		fmt.Printf("%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
