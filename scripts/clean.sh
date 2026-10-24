#!/bin/bash
# Cleanup script for Billy agent on Linux.
# Mirrors agent/internal/MITRE persistence/uninstaller artifacts.
# Run as the affected user; use sudo only where marked.

SUDO=""
[ "$(id -u)" -eq 0 ] && SUDO="sudo"

PERSIST_DIR="$HOME/.cache/.dbus"
HIDDEN_PATH="$PERSIST_DIR/.dbus-daemon"

echo "[*] Starting safe cleanup of Linux..."

# ==========================================
# 1. STOP SERVICES & KILL PROCESSES
# ==========================================
echo "[*] Stopping malicious services and processes..."

systemctl --user stop systemd-helper.service 2>/dev/null
systemctl --user disable systemd-helper.service 2>/dev/null
$SUDO systemctl stop systemd-helper.service 2>/dev/null
$SUDO systemctl disable systemd-helper.service 2>/dev/null

pkill -9 -f "$HIDDEN_PATH" 2>/dev/null
sleep 0.5

# ==========================================
# 2. REMOVE SYSTEMD UNIT + SYMLINK
# ==========================================
echo "[*] Removing systemd persistence..."

rm -f "$HOME/.config/systemd/user/systemd-helper.service"
rm -f "$HOME/.config/systemd/user/default.target.wants/systemd-helper.service"
$SUDO rm -f /etc/systemd/system/systemd-helper.service
systemctl --user daemon-reload 2>/dev/null
$SUDO systemctl daemon-reload 2>/dev/null

# ==========================================
# 3. REMOVE AUTOSTART DESKTOP ENTRY
# ==========================================
echo "[*] Cleaning autostart..."

rm -f "$HOME/.config/autostart/gnome-settings-daemon.desktop"
$SUDO rm -f /etc/xdg/autostart/gnome-settings-daemon.desktop

# ==========================================
# 4. CLEAN CRONTAB
# ==========================================
echo "[*] Cleaning crontab..."

if command -v crontab >/dev/null 2>&1; then
    crontab -l 2>/dev/null | grep -v "$HIDDEN_PATH" | crontab -
fi
$SUDO rm -f /etc/cron.d/sys-helper

# ==========================================
# 5. CLEAN SHELL RC FILES
# ==========================================
echo "[*] Cleaning shell rc files..."

for rc in "$HOME/.bashrc" "$HOME/.zshrc" "$HOME/.profile" "$HOME/.config/fish/config.fish"; do
    if [ -f "$rc" ] && grep -q "$HIDDEN_PATH" "$rc"; then
        sed -i "\|$HIDDEN_PATH|d" "$rc"
        sed -i '/Initialize system services/d; /Session initialization/d' "$rc"
        echo "[+] Cleaned: $rc"
    fi
done
$SUDO rm -f /etc/profile.d/01-sys-session.sh

# ==========================================
# 6. REMOVE BINARY AND PERSISTENCE DIR
# ==========================================
echo "[*] Removing program files..."

if [ -f "$HIDDEN_PATH" ]; then
    echo "[+] Deleting hidden binary: $HIDDEN_PATH"
    rm -f "$HIDDEN_PATH"
fi
if [ -d "$PERSIST_DIR" ]; then
    [ -z "$(ls -A "$PERSIST_DIR" 2>/dev/null)" ] && rm -rf "$PERSIST_DIR"
fi
rm -rf "$HOME/.cache/ffmpeg"

echo "[+] System is completely clean!"
echo "[!] NOTE: re-login required so no leftover session keeps the old environment."
