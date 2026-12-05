package updateutils

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func TestNormalizeManagedPath(t *testing.T) {
	t.Parallel()

	valid, err := NormalizeManagedPath(`7z\7z.dll`)
	if err != nil {
		t.Fatalf("expected managed path to be valid: %v", err)
	}
	if valid != "7z/7z.dll" {
		t.Fatalf("unexpected normalized path: %s", valid)
	}

	for _, value := range []string{"../LunaBox.exe", "/LunaBox.exe", `C:\LunaBox.exe`, "data/lunabox.db", "7z/../../lunabox.db", "Contents/Resources/../../etc/passwd", "Contents/Resources/bad/dir.lproj/InfoPlist.strings", "Contents/MacOS/Other"} {
		if _, err := NormalizeManagedPath(value); err == nil {
			t.Errorf("expected path %q to be rejected", value)
		}
	}

	for _, value := range []string{
		"Contents/MacOS/LunaBox",
		"Contents/Resources/bin/LunaBoxUpdater",
		"Contents/Resources/bin/lunacli",
		"Contents/Resources/bin/7zz",
		"Contents/Info.plist",
		"Contents/PkgInfo",
		"Contents/_CodeSignature/CodeResources",
		"Contents/Resources/AppIcon.icns",
		"Contents/Resources/zh-Hans.lproj/InfoPlist.strings",
		"Contents/Resources/en-US.lproj/InfoPlist.strings",
	} {
		got, err := NormalizeManagedPath(value)
		if err != nil {
			t.Fatalf("expected macOS managed path %q to be valid: %v", value, err)
		}
		if got != value {
			t.Fatalf("unexpected normalized macOS path: got %q, want %q", got, value)
		}
	}
}

func TestManifestEd25519SignAndVerify(t *testing.T) {
	t.Parallel()

	pub, priv, err := GenerateSigningKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	manifest := ReleaseManifest{
		SchemaVersion: ManifestSchemaVersion,
		Version:       "2.2.0",
		EventURL:      "https://updates.example.com/v1/events",
		Channels: map[string]ReleaseChannel{
			"darwin-arm64-installer": {
				Files: []ReleaseFile{{
					Path:          MacOSPrimaryExecutablePath,
					InstallPolicy: InstallPolicyAlways,
					TargetSHA256:  strings.Repeat("a", 64),
					TargetSize:    1024,
					Full: Artifact{
						URL:         "https://updates.example.com/v1/releases/2.2.0/assets/main.zst",
						Size:        512,
						SHA256:      strings.Repeat("b", 64),
						Compression: ArtifactCompressionZstd,
					},
				}},
			},
		},
	}

	if err := VerifyManifestSignature(&manifest, pub); err == nil {
		t.Fatal("expected unsigned manifest to be rejected")
	} else if FailureKindOf(err) != FailureKindSignature {
		t.Fatalf("expected %s, got %s", FailureKindSignature, FailureKindOf(err))
	}

	sig, err := SignManifest(&manifest, priv)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Signature = sig

	if err := VerifyManifestSignature(&manifest, pub); err != nil {
		t.Fatalf("expected valid signature, got %v", err)
	}

	// Tampering with any signed field invalidates the signature.
	tampered := manifest
	tampered.Version = "2.2.1"
	if err := VerifyManifestSignature(&tampered, pub); err == nil {
		t.Fatal("expected tampered manifest to fail verification")
	}

	otherPub, _, err := GenerateSigningKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifestSignature(&manifest, otherPub); err == nil {
		t.Fatal("expected wrong public key to fail verification")
	}
}

func TestTaskRejectsMixedPlatformPaths(t *testing.T) {
	t.Parallel()

	appDir := t.TempDir()
	workDir := t.TempDir()
	artifactPath := filepath.Join(workDir, "a.zst")
	task := &Task{
		SchemaVersion: TaskSchemaVersion,
		TransactionID: "mixed-test",
		TargetVersion: "2.2.0",
		BuildMode:     "installer",
		AppDir:        appDir,
		WorkDir:       workDir,
		WaitPID:       999999,
		RestartPath:   MacOSPrimaryExecutablePath,
		Files: []TaskFile{{
			Path:           "LunaBox.exe",
			Kind:           TaskFileKindFull,
			ArtifactPath:   artifactPath,
			ArtifactSize:   1,
			ArtifactSHA256: strings.Repeat("1", 64),
			TargetSHA256:   strings.Repeat("2", 64),
			TargetSize:     1,
		}},
	}
	if err := task.Validate(); err == nil || !strings.Contains(err.Error(), "macOS") {
		t.Fatalf("expected mixed platform rejection, got %v", err)
	}
}

func TestReleaseManifestRejectsInsecureEventURL(t *testing.T) {
	t.Parallel()

	manifest := ReleaseManifest{
		SchemaVersion: ManifestSchemaVersion,
		Version:       "2.0.0",
		EventURL:      "http://updates.example.com/v1/events",
		Channels: map[string]ReleaseChannel{
			"windows-amd64-portable": {},
		},
	}
	if _, err := manifest.Validate("windows-amd64-portable"); err == nil || !strings.Contains(err.Error(), "event url") {
		t.Fatalf("expected insecure event URL rejection, got %v", err)
	}
}

func TestPrepareZstdPatchAndFullFallback(t *testing.T) {
	t.Parallel()

	oldBytes := bytes.Repeat([]byte("old LunaBox executable block\n"), 4096)
	newBytes := append([]byte("new header\n"), oldBytes...)
	newBytes = append(newBytes, []byte("new trailer\n")...)

	appDir := t.TempDir()
	workDir := t.TempDir()
	sourcePath := filepath.Join(appDir, "duckdb.dll")
	if err := os.WriteFile(sourcePath, oldBytes, 0755); err != nil {
		t.Fatal(err)
	}

	patchPath := filepath.Join(workDir, "LunaBox.exe.zsdiff")
	encoder, err := zstd.NewWriter(nil, zstd.WithEncoderDictRaw(0, oldBytes), zstd.WithEncoderCRC(true))
	if err != nil {
		t.Fatal(err)
	}
	patchBytes := encoder.EncodeAll(newBytes, nil)
	encoder.Close()
	if err := os.WriteFile(patchPath, patchBytes, 0600); err != nil {
		t.Fatal(err)
	}

	patchTask := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindPatch,
		ArtifactPath:   patchPath,
		ArtifactSize:   int64(len(patchBytes)),
		ArtifactSHA256: hashBytes(patchBytes),
		Compression:    ArtifactCompressionZstd,
		SourceSHA256:   hashBytes(oldBytes),
		TargetSHA256:   hashBytes(newBytes),
		TargetSize:     int64(len(newBytes)),
	})
	if err := Prepare(patchTask); err != nil {
		t.Fatalf("prepare patch: %v", err)
	}
	assertFileBytes(t, localPath(stagingDir(patchTask), "duckdb.dll"), newBytes)

	fullPath := filepath.Join(workDir, "LunaBox.exe.zst")
	fullEncoder, err := zstd.NewWriter(nil, zstd.WithEncoderCRC(true))
	if err != nil {
		t.Fatal(err)
	}
	fullBytes := fullEncoder.EncodeAll(newBytes, nil)
	fullEncoder.Close()
	if err := os.WriteFile(fullPath, fullBytes, 0600); err != nil {
		t.Fatal(err)
	}

	fullTask := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindFull,
		ArtifactPath:   fullPath,
		ArtifactSize:   int64(len(fullBytes)),
		ArtifactSHA256: hashBytes(fullBytes),
		Compression:    ArtifactCompressionZstd,
		TargetSHA256:   hashBytes(newBytes),
		TargetSize:     int64(len(newBytes)),
	})
	if err := Prepare(fullTask); err != nil {
		t.Fatalf("prepare full fallback: %v", err)
	}
	assertFileBytes(t, localPath(stagingDir(fullTask), "duckdb.dll"), newBytes)
}

func TestPrepareConsecutiveZstdPatchChain(t *testing.T) {
	t.Parallel()

	oldBytes := []byte("old executable contents")
	middleBytes := []byte("middle executable contents")
	newBytes := []byte("new executable contents")
	appDir := t.TempDir()
	workDir := t.TempDir()
	sourcePath := filepath.Join(appDir, "duckdb.dll")
	if err := os.WriteFile(sourcePath, oldBytes, 0755); err != nil {
		t.Fatal(err)
	}

	makePatch := func(name string, source []byte, target []byte) string {
		t.Helper()
		encoder, err := zstd.NewWriter(nil, zstd.WithEncoderDictRaw(0, source), zstd.WithEncoderCRC(true))
		if err != nil {
			t.Fatal(err)
		}
		patchBytes := encoder.EncodeAll(target, nil)
		encoder.Close()
		patchPath := filepath.Join(workDir, name)
		if err := os.WriteFile(patchPath, patchBytes, 0600); err != nil {
			t.Fatal(err)
		}
		return patchPath
	}
	firstPatch := makePatch("old-middle.zsdiff", oldBytes, middleBytes)
	secondPatch := makePatch("middle-new.zsdiff", middleBytes, newBytes)

	task := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindPatch,
		ArtifactPath:   firstPatch,
		ArtifactSize:   fileSize(t, firstPatch),
		ArtifactSHA256: fileHash(t, firstPatch),
		Compression:    ArtifactCompressionZstd,
		SourceSHA256:   hashBytes(oldBytes),
		TargetSHA256:   hashBytes(newBytes),
		TargetSize:     int64(len(newBytes)),
		PatchChain: []TaskPatch{
			{ArtifactPath: firstPatch, ArtifactSize: fileSize(t, firstPatch), ArtifactSHA256: fileHash(t, firstPatch), Compression: ArtifactCompressionZstd, SourceSHA256: hashBytes(oldBytes), TargetSHA256: hashBytes(middleBytes), TargetSize: int64(len(middleBytes))},
			{ArtifactPath: secondPatch, ArtifactSize: fileSize(t, secondPatch), ArtifactSHA256: fileHash(t, secondPatch), Compression: ArtifactCompressionZstd, SourceSHA256: hashBytes(middleBytes), TargetSHA256: hashBytes(newBytes), TargetSize: int64(len(newBytes))},
		},
	})
	if err := Prepare(task); err != nil {
		t.Fatal(err)
	}
	assertFileBytes(t, localPath(stagingDir(task), "duckdb.dll"), newBytes)
}

func TestPrepareRejectsWrongPatchSource(t *testing.T) {
	t.Parallel()

	appDir := t.TempDir()
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(appDir, "duckdb.dll"), []byte("installed"), 0755); err != nil {
		t.Fatal(err)
	}
	patchPath := filepath.Join(workDir, "patch.zsdiff")
	if err := os.WriteFile(patchPath, []byte("not reached"), 0600); err != nil {
		t.Fatal(err)
	}
	task := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindPatch,
		ArtifactPath:   patchPath,
		ArtifactSize:   11,
		ArtifactSHA256: hashBytes([]byte("not reached")),
		Compression:    ArtifactCompressionZstd,
		SourceSHA256:   strings.Repeat("0", 64),
		TargetSHA256:   strings.Repeat("1", 64),
		TargetSize:     1,
	})
	if err := Prepare(task); err == nil || !strings.Contains(err.Error(), "verify patch source") {
		t.Fatalf("expected source hash failure, got %v", err)
	} else if kind := FailureKindOf(err); kind != FailureKindSource {
		t.Fatalf("expected %s, got %s", FailureKindSource, kind)
	}
}

func TestPreparedMarkerRejectsTaskChangesBeforeCommit(t *testing.T) {
	t.Parallel()

	appDir := t.TempDir()
	workDir := t.TempDir()
	newBytes := []byte("new duckdb")
	artifactPath := filepath.Join(workDir, "duckdb.full")
	if err := os.WriteFile(artifactPath, newBytes, 0600); err != nil {
		t.Fatal(err)
	}
	task := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindFull,
		ArtifactPath:   artifactPath,
		ArtifactSize:   int64(len(newBytes)),
		ArtifactSHA256: hashBytes(newBytes),
		Compression:    ArtifactCompressionNone,
		TargetSHA256:   hashBytes(newBytes),
		TargetSize:     int64(len(newBytes)),
	})
	if err := Prepare(task); err != nil {
		t.Fatal(err)
	}

	task.RestartArgs = []string{"--unexpected"}
	err := Commit(task)
	if err == nil || !strings.Contains(err.Error(), "task was modified") {
		t.Fatalf("expected modified task rejection, got %v", err)
	}
	if ShouldRestartAfterCommit(err) {
		t.Fatal("a pre-exit validation failure must not restart LunaBox")
	}
}

func TestRollbackFailurePreventsRestart(t *testing.T) {
	t.Parallel()

	err := &unsafeRestartCommitError{err: os.ErrPermission}
	if ShouldRestartAfterCommit(err) {
		t.Fatal("an incomplete rollback must not restart LunaBox")
	}
}

func TestRollbackRecoversReplacementBeforeFinalJournalWrite(t *testing.T) {
	t.Parallel()

	appDir := t.TempDir()
	workDir := t.TempDir()
	task := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindFull,
		ArtifactPath:   filepath.Join(workDir, "unused"),
		ArtifactSize:   1,
		ArtifactSHA256: strings.Repeat("1", 64),
		TargetSHA256:   strings.Repeat("2", 64),
		TargetSize:     1,
	})
	targetPath := filepath.Join(appDir, "duckdb.dll")
	backupPath := filepath.Join(appDir, ".duckdb.dll.test-transaction.bak")
	if err := os.WriteFile(targetPath, []byte("new"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backupPath, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	journal := &transactionJournal{
		TransactionID: task.TransactionID,
		Status:        "applying",
		Entries: []transactionJournalEntry{{
			Path:          "duckdb.dll",
			SwapPath:      filepath.Join(appDir, ".duckdb.dll.test-transaction.new"),
			BackupPath:    backupPath,
			TargetExisted: true,
			Attempted:     true,
			Applied:       false,
		}},
	}
	if err := rollbackTransaction(task, journal); err != nil {
		t.Fatal(err)
	}
	assertFileBytes(t, targetPath, []byte("old"))
}

func TestRollbackRemovesNewFileWhenRenameConsumedSwap(t *testing.T) {
	t.Parallel()

	appDir := t.TempDir()
	workDir := t.TempDir()
	task := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindFull,
		ArtifactPath:   filepath.Join(workDir, "unused"),
		ArtifactSize:   1,
		ArtifactSHA256: strings.Repeat("1", 64),
		TargetSHA256:   strings.Repeat("2", 64),
		TargetSize:     1,
	})
	targetPath := filepath.Join(appDir, "duckdb.dll")
	if err := os.WriteFile(targetPath, []byte("new"), 0755); err != nil {
		t.Fatal(err)
	}
	journal := &transactionJournal{
		TransactionID: task.TransactionID,
		Status:        "applying",
		Entries: []transactionJournalEntry{{
			Path:          "duckdb.dll",
			SwapPath:      filepath.Join(appDir, ".duckdb.dll.test-transaction.new"),
			BackupPath:    filepath.Join(appDir, ".duckdb.dll.test-transaction.bak"),
			TargetExisted: false,
			Attempted:     true,
		}},
	}
	if err := rollbackTransaction(task, journal); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		t.Fatalf("new target should be removed, stat error: %v", err)
	}
}

func TestPrepareAndCommitFullUpdate(t *testing.T) {
	t.Parallel()

	appDir := t.TempDir()
	workDir := t.TempDir()
	oldBytes := []byte("old duckdb")
	newBytes := []byte("new duckdb")
	targetPath := filepath.Join(appDir, "duckdb.dll")
	if err := os.WriteFile(targetPath, oldBytes, 0755); err != nil {
		t.Fatal(err)
	}
	artifactPath := filepath.Join(workDir, "duckdb.full")
	if err := os.WriteFile(artifactPath, newBytes, 0600); err != nil {
		t.Fatal(err)
	}
	task := testTask(appDir, workDir, TaskFile{
		Path:           "duckdb.dll",
		Kind:           TaskFileKindFull,
		ArtifactPath:   artifactPath,
		ArtifactSize:   int64(len(newBytes)),
		ArtifactSHA256: hashBytes(newBytes),
		Compression:    ArtifactCompressionNone,
		TargetSHA256:   hashBytes(newBytes),
		TargetSize:     int64(len(newBytes)),
	})
	if err := Prepare(task); err != nil {
		t.Fatal(err)
	}
	if err := Commit(task); err != nil {
		t.Fatal(err)
	}
	assertFileBytes(t, targetPath, newBytes)
	if _, err := os.Stat(filepath.Join(workDir, "transaction.json")); !os.IsNotExist(err) {
		t.Fatalf("transaction journal should be cleaned up, stat error: %v", err)
	}
	if _, err := os.Stat(stagingDir(task)); !os.IsNotExist(err) {
		t.Fatalf("prepared files should be cleaned up, stat error: %v", err)
	}
}

func testTask(appDir string, workDir string, file TaskFile) *Task {
	return &Task{
		SchemaVersion: TaskSchemaVersion,
		TransactionID: "test-transaction",
		TargetVersion: "9.9.9",
		BuildMode:     "portable",
		AppDir:        appDir,
		WorkDir:       workDir,
		WaitPID:       999999,
		RestartPath:   "LunaBox.exe",
		Files:         []TaskFile{file},
	}
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func fileHash(t *testing.T, filePath string) string {
	t.Helper()
	hash, _, err := FileSHA256(filePath)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func fileSize(t *testing.T, filePath string) int64 {
	t.Helper()
	_, size, err := FileSHA256(filePath)
	if err != nil {
		t.Fatal(err)
	}
	return size
}

func assertFileBytes(t *testing.T, filePath string, expected []byte) {
	t.Helper()
	actual, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, expected) {
		t.Fatalf("file contents differ: got %d bytes, want %d", len(actual), len(expected))
	}
}
