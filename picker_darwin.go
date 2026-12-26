package main

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
)

func chooseKey(ctx context.Context) (string, error) {
	const dialog = `try
 activate
 return POSIX path of (choose file with prompt "FoxTunnel - SSH private key / SSH 私钥" with invisibles)
 on error number -128
 return ""
 end try`
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", dialog).Output()
	return strings.TrimSuffix(string(out), "\n"), err
}

func promptPassword(ctx context.Context, c Config) ([]byte, error) {
	const script = `on run argv
 activate
 set reply to display dialog (item 1 of argv) with title "FoxTunnel - SSH" default answer "" with hidden answer
 return text returned of reply
 end run`
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, "--", c.passwordLabel()).Output()
	return bytes.TrimSuffix(out, []byte{'\n'}), err
}
