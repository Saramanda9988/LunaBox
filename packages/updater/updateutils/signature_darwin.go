//go:build darwin

package updateutils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func verifyAuthenticode(filePath string) error {
	return nil
}

// verifyStagedTarget assembles a shadow copy of the updated macOS .app bundle
// inside WorkDir before LunaBox exits and checks both its CFBundleIdentifier
// and deep codesign integrity.
func verifyStagedTarget(task *Task) error {
	if task == nil || !task.IsMacOSBundle() {
		return nil
	}

	verifyRoot := filepath.Join(task.WorkDir, "verify")
	verifyApp := filepath.Join(verifyRoot, "LunaBox.app")
	if err := os.RemoveAll(verifyRoot); err != nil {
		return fmt.Errorf("reset macOS bundle verification directory: %w", err)
	}
	defer os.RemoveAll(verifyRoot)

	if err := os.MkdirAll(verifyApp, 0755); err != nil {
		return fmt.Errorf("create macOS bundle verification directory: %w", err)
	}

	sourceContents := filepath.Join(task.AppDir, "Contents")
	verifyContents := filepath.Join(verifyApp, "Contents")
	if err := cloneOrCopyDir(sourceContents, verifyContents); err != nil {
		return fmt.Errorf("stage existing macOS bundle contents for verification: %w", err)
	}

	for _, file := range task.Files {
		stagedPath := localPath(stagingDir(task), file.Path)
		targetPath := localPath(verifyApp, file.Path)
		if err := copyFileWithMode(stagedPath, targetPath, ManagedFileMode(file.Path)); err != nil {
			return fmt.Errorf("overlay staged %s into verification bundle: %w", file.Path, err)
		}
	}

	infoPlistPath := filepath.Join(verifyApp, "Contents", "Info.plist")
	bundleIDOutput, err := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print :CFBundleIdentifier", infoPlistPath).CombinedOutput()
	if err != nil {
		return fmt.Errorf("read macOS CFBundleIdentifier: %s: %w", strings.TrimSpace(string(bundleIDOutput)), err)
	}
	bundleID := strings.TrimSpace(string(bundleIDOutput))
	if bundleID != MacOSBundleIdentifier {
		return fmt.Errorf("unexpected macOS bundle identifier %q (expected %q)", bundleID, MacOSBundleIdentifier)
	}

	codesignOutput, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", verifyApp).CombinedOutput()
	if err != nil {
		return fmt.Errorf("verify macOS bundle code signature: %s: %w", strings.TrimSpace(string(codesignOutput)), err)
	}
	return nil
}

func cloneOrCopyDir(source string, destination string) error {
	// Prefer APFS copy-on-write cloning (near-instant, negligible extra disk use)
	// and fall back to ditto when source and WorkDir are on different filesystems.
	if err := exec.Command("/bin/cp", "-cR", source, destination).Run(); err == nil {
		return nil
	}
	_ = os.RemoveAll(destination)
	output, err := exec.Command("/usr/bin/ditto", source, destination).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ditto %s: %s: %w", source, strings.TrimSpace(string(output)), err)
	}
	return nil
}
