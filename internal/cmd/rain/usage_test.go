package rain

import (
	"strings"
	"testing"

	"github.com/awesome-foundation/cfnrain/internal/cmd/stackset"
	"github.com/awesome-foundation/cfnrain/internal/console"
	"github.com/gookit/color"
	"github.com/spf13/cobra"
)

func TestCommandPlaceholderUsesTerminalForeground(t *testing.T) {
	oldIsTTY, oldNoColour := console.IsTTY, console.NoColour
	console.IsTTY, console.NoColour = true, false
	oldColorEnabled := color.Enable
	color.Enable = true
	color.ForceColor()
	t.Cleanup(func() {
		console.IsTTY, console.NoColour = oldIsTTY, oldNoColour
		color.Enable = oldColorEnabled
		color.RevertColorLevel()
	})

	for _, command := range []*cobra.Command{Cmd, stackset.StackSetCmd} {
		t.Run(command.CommandPath(), func(t *testing.T) {
			usage := command.UsageString()
			want := "  " + command.CommandPath() + " [command]"
			for line := range strings.SplitSeq(usage, "\n") {
				if color.ClearCode(line) != want {
					continue
				}
				if !strings.HasSuffix(line, color.ResetSet+" [command]") {
					t.Errorf("usage line = %q, want a coloured command path followed by a plain [command] placeholder", line)
				}
				return
			}
			t.Errorf("usage does not contain %q", want)
		})
	}
}
