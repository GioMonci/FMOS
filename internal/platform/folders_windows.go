package platform

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// WindowsFolder returns the Windows folder, usually C:\Windows. FMOS finds
// built-in tools through it instead of trusting whatever is first on PATH.
func WindowsFolder() (string, error) {
	folder := os.Getenv("SystemRoot")
	if folder == "" {
		return "", errors.New("the Windows folder (SystemRoot) is not set")
	}
	return folder, nil
}

// ProgramFilesFolder returns the Program Files folder, usually
// C:\Program Files, as Windows itself reports it, so FMOS finds tools there,
// such as Microsoft Defender's MpCmdRun.exe.
func ProgramFilesFolder() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
}
