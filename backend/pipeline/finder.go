package pipeline

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type UnityInstallation struct {
	Version string `json:"version"`
	Path    string `json:"path"`
}

func FindExecutableInPath(root string) string {
	exeName := "Unity.exe"
	if runtime.GOOS != "windows" {
		exeName = "Unity"
	}

	var foundPath string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}

		rel, _ := filepath.Rel(root, path)
		if strings.Count(rel, string(os.PathSeparator)) > 3 {
			return filepath.SkipDir
		}

		if !info.IsDir() && info.Name() == exeName {
			if strings.Contains(path, "Editor") {
				foundPath = path
				return filepath.SkipDir
			}
			foundPath = path
		}
		return nil
	})
	return foundPath
}

func ScanForInstallations(root string) []UnityInstallation {
	installations := []UnityInstallation{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return installations
	}

	for _, entry := range entries {
		if entry.IsDir() {
			fullPath := filepath.Join(root, entry.Name())
			exePath := FindExecutableInPath(fullPath)
			if exePath != "" {
				v, err := GetUnityVersion(exePath)
				if err != nil {
					v = entry.Name()
				}
				installations = append(installations, UnityInstallation{
					Version: v,
					Path:    exePath,
				})
			}
		}
	}
	return installations
}

func GetUnityVersion(exePath string) (string, error) {
	if exePath == "" {
		return "", fmt.Errorf("kein Pfad")
	}
	cmd := exec.Command(exePath, "-version", "-batchmode", "-quit")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func FindUnity() string {
	base := `C:\Program Files\Unity\Hub\Editor`
	if runtime.GOOS != "windows" {
		base = "/Applications/Unity/Hub/Editor"
	}
	return FindExecutableInPath(base)
}
