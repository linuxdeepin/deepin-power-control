# Runtime dependencies

deepin-power-control uses the following runtime interfaces:

- **TLP** – the Linux power management toolkit, invoked through its
  command-line interface when installed and `tlp.service` is active.
  Licensed under GPL-2.0-or-later.
- **power-profiles-daemon compatible D-Bus service** – standard fallback
  through `org.freedesktop.UPower.PowerProfiles` (with the legacy
  `net.hadess.PowerProfiles` name as a compatibility fallback) when TLP is
  missing or inactive. No distribution-specific configuration files are read
  or modified.
- **iw** – used for wireless power management support.

TLP and iw are not linked into the binary and are only executed at runtime.
The D-Bus fallback talks to the system bus; it does not link the daemon.
