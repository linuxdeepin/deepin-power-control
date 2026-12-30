// SPDX-FileCopyrightText: 2026 UnionTech Software Technology Co., Ltd.
//
// SPDX-License-Identifier: GPL-3.0-or-later

// Package ppd implements the FreeDesktop power-profiles-daemon D-Bus fallback.
package ppd

import (
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"

	"deepin-power-control/internal/global"
)

const (
	propertiesInterface = "org.freedesktop.DBus.Properties"

	primaryService = "org.freedesktop.UPower.PowerProfiles"
	primaryPath    = "/org/freedesktop/UPower/PowerProfiles"
	primaryIface   = "org.freedesktop.UPower.PowerProfiles"

	legacyService = "net.hadess.PowerProfiles"
	legacyPath    = "/net/hadess/PowerProfiles"
	legacyIface   = "net.hadess.PowerProfiles"
)

type endpoint struct {
	service string
	path    dbus.ObjectPath
	iface   string
}

var endpoints = []endpoint{
	{service: primaryService, path: primaryPath, iface: primaryIface},
	{service: legacyService, path: legacyPath, iface: legacyIface},
}

// ProfileForMode maps a DDE power mode to a standard Power Profiles profile.
// lowbat has no separate standard profile and maps to power-saver.
func ProfileForMode(mode string) (string, error) {
	switch mode {
	case "performance":
		return "performance", nil
	case "balance":
		return "balanced", nil
	case "saving", "lowbat":
		return "power-saver", nil
	default:
		return "", fmt.Errorf("unsupported power mode %q for power-profiles-daemon fallback", mode)
	}
}

// SetMode switches the active profile through the standard FreeDesktop
// org.freedesktop.UPower.PowerProfiles D-Bus interface. The legacy
// net.hadess.PowerProfiles name is tried only if the primary name fails.
func SetMode(mode string, devIdle bool) error {
	profile, err := ProfileForMode(mode)
	if err != nil {
		return err
	}
	if devIdle {
		global.Info("Device idle power saving is not available through power-profiles-daemon; ignoring --dev-idle")
	}

	conn, err := dbus.SystemBus()
	if err != nil {
		return fmt.Errorf("connect to system D-Bus: %w", err)
	}
	return setActiveProfileWith(conn, profile, setActiveProfile)
}

func setActiveProfileWith(conn *dbus.Conn, profile string, set func(*dbus.Conn, endpoint, string) error) error {
	var errs []error
	for _, ep := range endpoints {
		err := set(conn, ep, profile)
		if err == nil {
			global.Debug("Set power-profiles-daemon ActiveProfile to %q via %s", profile, ep.service)
			return nil
		}
		global.Debug("Failed to set power-profiles-daemon ActiveProfile %q via %s: %v", profile, ep.service, err)
		errs = append(errs, fmt.Errorf("%s: %w", ep.service, err))
	}
	return fmt.Errorf("set power-profiles-daemon ActiveProfile to %q: %w", profile, errors.Join(errs...))
}

func setActiveProfile(conn *dbus.Conn, ep endpoint, profile string) error {
	obj := conn.Object(ep.service, ep.path)
	call := obj.Call(propertiesInterface+".Set", 0, ep.iface, "ActiveProfile", dbus.MakeVariant(profile))
	return call.Err
}
