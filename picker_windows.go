package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func chooseKey(ctx context.Context) (string, error) {
	// No user input is interpolated into the script. Only the path is returned.
	const dialog = `[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
 $ErrorActionPreference='Stop'
 Add-Type -AssemblyName System.Windows.Forms
 $d=New-Object System.Windows.Forms.OpenFileDialog
 $d.Title='FoxTunnel - SSH private key / SSH 私钥'
 $d.InitialDirectory=Join-Path $HOME '.ssh'
 $d.CheckFileExists=$true
 $d.RestoreDirectory=$true
 try { if ($d.ShowDialog() -eq 'OK') { [Console]::Write($d.FileName) } } finally { $d.Dispose() }`
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-STA", "-Command", dialog)
	hide(cmd)
	out, err := cmd.Output()
	return strings.TrimPrefix(string(out), "\ufeff"), err
}

func promptPassword(ctx context.Context, c Config) ([]byte, error) {
	const dialog = `$ErrorActionPreference='Stop'
 [Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
 Add-Type -AssemblyName System.Windows.Forms
 $form=New-Object Windows.Forms.Form
 $form.Text='FoxTunnel - SSH'
 $form.StartPosition='CenterScreen'
 $form.TopMost=$true
 $form.ClientSize=New-Object Drawing.Size(460,156)
 $form.FormBorderStyle='FixedDialog'
 $form.MaximizeBox=$false
 $label=New-Object Windows.Forms.Label
 $label.SetBounds(18,12,424,48)
 $label.Text=$env:FOX_LABEL
 $box=New-Object Windows.Forms.TextBox
 $box.SetBounds(18,62,424,28)
 $box.UseSystemPasswordChar=$true
 $ok=New-Object Windows.Forms.Button
 $ok.Text='OK'
 $ok.SetBounds(242,106,94,32)
 $ok.DialogResult='OK'
 $cancel=New-Object Windows.Forms.Button
 $cancel.Text=$env:FOX_CANCEL
 $cancel.SetBounds(348,106,94,32)
 $cancel.DialogResult='Cancel'
 $form.AcceptButton=$ok
 $form.CancelButton=$cancel
 $form.Controls.AddRange(@($label,$box,$ok,$cancel))
 $form.ActiveControl=$box
 try{if($form.ShowDialog() -eq 'OK'){[Console]::Write($box.Text)}}finally{$form.Dispose()}`
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-STA", "-Command", dialog)
	cmd.Env = append(os.Environ(), "FOX_LABEL="+c.passwordLabel(), "FOX_CANCEL="+currentLanguage().text("取消"))
	hide(cmd)
	return cmd.Output()
}
