// SPDX-FileCopyrightText: 2026 UnionTech Software Technology Co., Ltd.
//
// SPDX-License-Identifier: GPL-3.0-or-later

// Package tlp reports whether TLP is the active power controller.
package tlp

import (
	"context"
	"os"
	"os/exec"
	"time"

	"deepin-power-control/internal/global"
)

const (
	tlpServiceName = "tlp.service"
	checkTimeout   = 5 * time.Second
)

// Active reports whether the TLP executable exists and tlp.service is active.
// TLP is a oneshot service with RemainAfterExit=yes, so an active unit is its
// persistent "running" state.
func Active() bool {
	return activeAt(global.CmdTlp, "/usr/bin/systemctl")
}

func activeAt(tlpBinary, systemctlPath string) bool {
	if !isExecutable(tlpBinary) {
		global.Debug("TLP binary %s is missing or not executable", tlpBinary)
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	// The command path and arguments are fixed system values; no user input
	// is passed to the shell (none is involved).
	if err := exec.CommandContext(ctx, systemctlPath, "is-active", "--quiet", tlpServiceName).Run(); err != nil {
		global.Debug("TLP service %s is not active: %v", tlpServiceName, err)
		return false
	}
	return true
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}
