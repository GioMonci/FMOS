package monitor

import (
	"encoding/base64"
	"path/filepath"
	"strings"

	"github.com/GioMonci/FMOS/internal/platform"
	"github.com/GioMonci/FMOS/internal/runner"
)

// signatureScript checks each program file's digital signature with
// Get-AuthenticodeSignature, which also understands the catalog signatures
// most of Windows' own files use. It only reads. The paths are put in where
// PATHS is, base64-encoded, so no file name can change what the script does.
const signatureScript = `$ErrorActionPreference = 'Stop'
$paths = @(PATHS)
for ($i = 0; $i -lt $paths.Count; $i++) {
  try {
    $path = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($paths[$i]))
    $s = Get-AuthenticodeSignature -LiteralPath $path
    $signer = ''
    if ($s.SignerCertificate) { $signer = $s.SignerCertificate.GetNameInfo('SimpleName', $false) }
    'FMOS signature|{0}|{1}|{2}' -f $i, $s.Status, $signer
  } catch { 'FMOS signature|{0}|Unreadable|' -f $i }
}`

// SignatureCommand returns the read-only command that checks the given
// program files' signatures, and false when there is nothing to check.
func SignatureCommand(paths []string) (runner.Command, bool) {
	if len(paths) == 0 {
		return runner.Command{}, false
	}
	encoded := make([]string, len(paths))
	for i, path := range paths {
		encoded[i] = "'" + base64.StdEncoding.EncodeToString([]byte(path)) + "'"
	}
	script := strings.Replace(signatureScript, "PATHS", strings.Join(encoded, ","), 1)
	program := "powershell.exe"
	if windowsFolder, err := platform.WindowsFolder(); err == nil {
		program = filepath.Join(windowsFolder, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	}
	return runner.Command{Program: program, Args: []string{"-NoProfile", "-NonInteractive", "-Command", script}}, true
}

// WindowsFolder returns the Windows folder for Advice, or "" when unknown.
func WindowsFolder() string {
	folder, err := platform.WindowsFolder()
	if err != nil {
		return ""
	}
	return folder
}
