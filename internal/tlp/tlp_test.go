// SPDX-FileCopyrightText: 2026 UnionTech Software Technology Co., Ltd.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package tlp

import (
	"os"
	"path/filepath"
	"testing"
)

func writeScript(t *testing.T, dir, name, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestActiveAt(t *testing.T) {
	dir := t.TempDir()

	executable := writeScript(t, dir, "tlp", "#!/bin/sh\nexit 0\n", 0755)
	nonExecutable := writeScript(t, dir, "tlp-noexec", "#!/bin/sh\nexit 0\n", 0644)
	activeSystemctl := writeScript(t, dir, "systemctl-active", `#!/bin/sh
[ "$1" = "is-active" ] && [ "$2" = "--quiet" ] && [ "$3" = "tlp.service" ] && exit 0
exit 1
`, 0755)
	inactiveSystemctl := writeScript(t, dir, "systemctl-inactive", "#!/bin/sh\nexit 3\n", 0755)

	tests := []struct {
		name          string
		tlpBinary     string
		systemctl     string
		wantTLPActive bool
	}{
		{
			name:          "missing TLP binary",
			tlpBinary:     filepath.Join(dir, "missing"),
			systemctl:     activeSystemctl,
			wantTLPActive: false,
		},
		{
			name:          "non-executable TLP binary",
			tlpBinary:     nonExecutable,
			systemctl:     activeSystemctl,
			wantTLPActive: false,
		},
		{
			name:          "TLP service inactive",
			tlpBinary:     executable,
			systemctl:     inactiveSystemctl,
			wantTLPActive: false,
		},
		{
			name:          "TLP installed and active",
			tlpBinary:     executable,
			systemctl:     activeSystemctl,
			wantTLPActive: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := activeAt(tt.tlpBinary, tt.systemctl); got != tt.wantTLPActive {
				t.Fatalf("activeAt() = %v, want %v", got, tt.wantTLPActive)
			}
		})
	}
}
