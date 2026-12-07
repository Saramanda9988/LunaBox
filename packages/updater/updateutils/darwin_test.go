//go:build darwin

package updateutils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// TestMacOSBundlePrepareAndCommitVerifiesCodesign builds two genuine ad-hoc
// signed .app bundles (using a real Mach-O binary copied from /bin/echo) and
// verifies that Prepare checks Info.plist + deep codesign before Commit replaces
// files in place and keeps the updated bundle valid.
func TestMacOSBundlePrepareAndCommitVerifiesCodesign(t *testing.T) {
	if _, err := exec.LookPath("codesign"); err != nil {
		t.Skip("codesign is not available")
	}

	root := t.TempDir()
	installedApp := filepath.Join(root, "LunaBox.app")
	newApp := filepath.Join(root, "LunaBox-new.app")
	buildSignedTestBundle(t, installedApp, "1.0.0", "old-helper")
	buildSignedTestBundle(t, newApp, "1.1.0", "new-helper")

	workDir := filepath.Join(root, "work")
	if err := os.MkdirAll(workDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Build a task that patches Contents/MacOS/LunaBox and updates Info.plist +
	// CodeResources + lunacli, leaving unchanged resources (7zz, PkgInfo) intact.
	managedToUpdate := []string{
		"Contents/MacOS/LunaBox",
		"Contents/Info.plist",
		"Contents/_CodeSignature/CodeResources",
		"Contents/Resources/bin/lunacli",
	}
	var taskFiles []TaskFile
	for _, rel := range managedToUpdate {
		newPath := localPath(newApp, rel)
		newBytes, err := os.ReadFile(newPath)
		if err != nil {
			t.Fatal(err)
		}
		if rel == MacOSPrimaryExecutablePath {
			oldBytes, err := os.ReadFile(localPath(installedApp, rel))
			if err != nil {
				t.Fatal(err)
			}
			enc, err := zstd.NewWriter(nil, zstd.WithEncoderDictRaw(0, oldBytes), zstd.WithEncoderCRC(true))
			if err != nil {
				t.Fatal(err)
			}
			patchBytes := enc.EncodeAll(newBytes, nil)
			enc.Close()
			patchPath := filepath.Join(workDir, "main.zsdiff")
			if err := os.WriteFile(patchPath, patchBytes, 0600); err != nil {
				t.Fatal(err)
			}
			taskFiles = append(taskFiles, TaskFile{
				Path:           rel,
				Kind:           TaskFileKindPatch,
				ArtifactPath:   patchPath,
				ArtifactSize:   int64(len(patchBytes)),
				ArtifactSHA256: hashBytes(patchBytes),
				Compression:    ArtifactCompressionZstd,
				SourceSHA256:   hashBytes(oldBytes),
				TargetSHA256:   hashBytes(newBytes),
				TargetSize:     int64(len(newBytes)),
			})
			continue
		}

		enc, err := zstd.NewWriter(nil, zstd.WithEncoderCRC(true))
		if err != nil {
			t.Fatal(err)
		}
		fullBytes := enc.EncodeAll(newBytes, nil)
		enc.Close()
		fullPath := filepath.Join(workDir, filepath.Base(rel)+".zst")
		if err := os.WriteFile(fullPath, fullBytes, 0600); err != nil {
			t.Fatal(err)
		}
		taskFiles = append(taskFiles, TaskFile{
			Path:           rel,
			Kind:           TaskFileKindFull,
			ArtifactPath:   fullPath,
			ArtifactSize:   int64(len(fullBytes)),
			ArtifactSHA256: hashBytes(fullBytes),
			Compression:    ArtifactCompressionZstd,
			TargetSHA256:   hashBytes(newBytes),
			TargetSize:     int64(len(newBytes)),
		})
	}

	task := &Task{
		SchemaVersion: TaskSchemaVersion,
		TransactionID: "macos-bundle-test",
		TargetVersion: "1.1.0",
		BuildMode:     "installer",
		AppDir:        installedApp,
		WorkDir:       workDir,
		WaitPID:       999999,
		RestartPath:   MacOSPrimaryExecutablePath,
		Files:         taskFiles,
	}

	if err := Prepare(task); err != nil {
		t.Fatalf("Prepare(macOS bundle) failed: %v", err)
	}
	if err := Commit(task); err != nil {
		t.Fatalf("Commit(macOS bundle) failed: %v", err)
	}

	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", installedApp).CombinedOutput(); err != nil {
		t.Fatalf("updated macOS bundle failed codesign verification: %s: %v", string(out), err)
	}

	// Verify tampering with Info.plist without matching CodeResources fails Prepare.
	badWorkDir := filepath.Join(root, "bad-work")
	if err := os.MkdirAll(badWorkDir, 0755); err != nil {
		t.Fatal(err)
	}
	tamperedPlist := []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?><plist version=\"1.0\"><dict><key>CFBundleIdentifier</key><string>" + MacOSBundleIdentifier + "</string><key>CFBundleExecutable</key><string>LunaBox</string><key>CFBundleShortVersionString</key><string>9.9.9</string></dict></plist>")
	tamperedPath := filepath.Join(badWorkDir, "Info.plist.full")
	if err := os.WriteFile(tamperedPath, tamperedPlist, 0600); err != nil {
		t.Fatal(err)
	}
	badTask := &Task{
		SchemaVersion: TaskSchemaVersion,
		TransactionID: "macos-bad-sig",
		TargetVersion: "9.9.9",
		BuildMode:     "installer",
		AppDir:        installedApp,
		WorkDir:       badWorkDir,
		WaitPID:       999999,
		RestartPath:   MacOSPrimaryExecutablePath,
		Files: []TaskFile{{
			Path:           "Contents/Info.plist",
			Kind:           TaskFileKindFull,
			ArtifactPath:   tamperedPath,
			ArtifactSize:   int64(len(tamperedPlist)),
			ArtifactSHA256: hashBytes(tamperedPlist),
			Compression:    ArtifactCompressionNone,
			TargetSHA256:   hashBytes(tamperedPlist),
			TargetSize:     int64(len(tamperedPlist)),
		}},
	}
	if err := Prepare(badTask); err == nil {
		t.Fatal("expected codesign verification failure for tampered bundle")
	} else if FailureKindOf(err) != FailureKindSignature {
		t.Fatalf("expected %s, got %s (%v)", FailureKindSignature, FailureKindOf(err), err)
	}
}

func buildSignedTestBundle(t *testing.T, appDir string, ver string, cliPayload string) {
	t.Helper()
	for _, sub := range []string{"Contents/MacOS", "Contents/Resources/bin"} {
		if err := os.MkdirAll(filepath.Join(appDir, sub), 0755); err != nil {
			t.Fatal(err)
		}
	}
	// Copy a tiny real Mach-O executable from /bin/echo so codesign signs it cleanly.
	echoBytes, err := os.ReadFile("/bin/echo")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "Contents/MacOS/LunaBox"), echoBytes, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "Contents/Resources/bin/LunaBoxUpdater"), echoBytes, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "Contents/Resources/bin/7zz"), echoBytes, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "Contents/Resources/bin/lunacli"), []byte("#!/bin/sh\necho "+cliPayload+"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "Contents/PkgInfo"), []byte("APPL????"), 0644); err != nil {
		t.Fatal(err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>LunaBox</string>
	<key>CFBundleIdentifier</key>
	<string>%s</string>
	<key>CFBundleName</key>
	<string>LunaBox</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>%s</string>
	<key>CFBundleVersion</key>
	<string>%s</string>
</dict>
</plist>
`, MacOSBundleIdentifier, ver, ver)
	if err := os.WriteFile(filepath.Join(appDir, "Contents/Info.plist"), []byte(plist), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/usr/bin/codesign", "--force", "--deep", "--sign", "-", appDir).CombinedOutput(); err != nil {
		t.Fatalf("codesign test bundle failed: %s: %v", string(out), err)
	}
}
