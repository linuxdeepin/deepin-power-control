// SPDX-FileCopyrightText: 2026 UnionTech Software Technology Co., Ltd.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ppd

import (
	"errors"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestProfileForMode(t *testing.T) {
	tests := []struct {
		mode    string
		want    string
		wantErr bool
	}{
		{"performance", "performance", false},
		{"balance", "balanced", false},
		{"saving", "power-saver", false},
		{"lowbat", "power-saver", false},
		{"powersave", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			got, err := ProfileForMode(tt.mode)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ProfileForMode(%q) error = %v, wantErr %v", tt.mode, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("ProfileForMode(%q) = %q, want %q", tt.mode, got, tt.want)
			}
		})
	}
}

func TestSetActiveProfileWithFallsBackToLegacyName(t *testing.T) {
	var calls []string
	var gotProfile string
	err := setActiveProfileWith(nil, "power-saver", func(_ *dbus.Conn, ep endpoint, profile string) error {
		calls = append(calls, ep.service)
		gotProfile = profile
		if ep.service == primaryService {
			return errors.New("service unavailable")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotProfile != "power-saver" {
		t.Fatalf("profile = %q, want power-saver", gotProfile)
	}
	if len(calls) != 2 || calls[0] != primaryService || calls[1] != legacyService {
		t.Fatalf("calls = %v, want primary then legacy", calls)
	}
}

func TestSetActiveProfileWithReportsErrorWhenAllFail(t *testing.T) {
	err := setActiveProfileWith(nil, "performance", func(_ *dbus.Conn, ep endpoint, _ string) error {
		return errors.New("failed " + ep.service)
	})
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{`"performance"`, "failed " + primaryService, "failed " + legacyService} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
}
