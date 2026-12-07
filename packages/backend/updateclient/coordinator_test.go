package updateclient

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lunabox/updater/updateutils"
)

func TestManifestURLForVersion(t *testing.T) {
	got, err := manifestURLForVersion("https://updates.example.com/v1/releases/1.12.2/manifest", "v1.12.1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://updates.example.com/v1/releases/1.12.1/manifest" {
		t.Fatalf("unexpected manifest URL: %s", got)
	}
}

func TestResolvePatchChain(t *testing.T) {
	oldSHA := strings.Repeat("1", 64)
	middleSHA := strings.Repeat("2", 64)
	finalSHA := strings.Repeat("3", 64)
	patchOldToMiddle := updateutils.PatchArtifact{
		SourceVersion: "1.12.0",
		SourceSHA256:  oldSHA,
		Artifact:      updateutils.Artifact{URL: "https://updates.example.com/old-to-middle.zsdiff", Size: 1, SHA256: strings.Repeat("4", 64), Compression: updateutils.ArtifactCompressionZstd},
	}
	patchMiddleToFinal := updateutils.PatchArtifact{
		SourceVersion: "1.12.1",
		SourceSHA256:  middleSHA,
		Artifact:      updateutils.Artifact{URL: "https://updates.example.com/middle-to-final.zsdiff", Size: 1, SHA256: strings.Repeat("5", 64), Compression: updateutils.ArtifactCompressionZstd},
	}
	target := updateutils.ReleaseFile{Path: "LunaBox.exe", TargetSHA256: finalSHA, TargetSize: 3, Full: updateutils.Artifact{Size: 10}, Patch: &patchMiddleToFinal}
	resolver := func(version string) (*updateutils.ReleaseManifest, updateutils.ReleaseChannel, error) {
		if version != "1.12.1" {
			t.Fatalf("unexpected resolver version: %s", version)
		}
		return &updateutils.ReleaseManifest{Version: version}, updateutils.ReleaseChannel{Files: []updateutils.ReleaseFile{{
			Path: "LunaBox.exe", TargetSHA256: middleSHA, TargetSize: 2, Patch: &patchOldToMiddle,
		}}}, nil
	}

	chain, ok, err := resolvePatchChain(target, "1.12.0", oldSHA, resolver)
	if err != nil || !ok {
		t.Fatalf("expected patch chain, ok=%v err=%v", ok, err)
	}
	if len(chain) != 2 || chain[0].patch.SourceVersion != "1.12.0" || chain[1].patch.SourceVersion != "1.12.1" {
		t.Fatalf("unexpected patch chain: %+v", chain)
	}
}

func TestResolveMacOSAppBundle(t *testing.T) {
	root := t.TempDir()
	goodExe := filepath.Join(root, "LunaBox.app", "Contents", "MacOS", "LunaBox")
	if err := os.MkdirAll(filepath.Dir(goodExe), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(goodExe, []byte("exe"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "LunaBox.app", "Contents", "Info.plist"), []byte("<plist/>"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveMacOSAppBundle(goodExe)
	if err != nil {
		t.Fatalf("expected valid macOS bundle, got %v", err)
	}
	wantBundle := filepath.Join(root, "LunaBox.app")
	if eval, evalErr := filepath.EvalSymlinks(wantBundle); evalErr == nil {
		wantBundle = eval
	}
	if got != wantBundle {
		t.Fatalf("got bundle %q, want %q", got, wantBundle)
	}

	if _, err := resolveMacOSAppBundle("/Volumes/LunaBox/LunaBox.app/Contents/MacOS/LunaBox"); err == nil {
		t.Fatal("expected /Volumes/ path to be rejected")
	}
	transExe := filepath.Join(root, "AppTranslocation", "ABC", "d", "LunaBox.app", "Contents", "MacOS", "LunaBox")
	if err := os.MkdirAll(filepath.Dir(transExe), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "AppTranslocation", "ABC", "d", "LunaBox.app", "Contents", "Info.plist"), []byte("<plist/>"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveMacOSAppBundle(transExe); err == nil {
		t.Fatal("expected AppTranslocation path to be rejected")
	}
	if _, err := resolveMacOSAppBundle(filepath.Join(root, "dev", "LunaBox")); err == nil {
		t.Fatal("expected non-bundle binary to be rejected")
	}
}

func TestDecodeAndVerifyManifestSignature(t *testing.T) {
	pub, priv, err := updateutils.GenerateSigningKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	manifest := updateutils.ReleaseManifest{
		SchemaVersion: updateutils.ManifestSchemaVersion,
		Version:       "2.2.0",
		Channels: map[string]updateutils.ReleaseChannel{
			"darwin-arm64-installer": {
				Files: []updateutils.ReleaseFile{{
					Path:          updateutils.MacOSPrimaryExecutablePath,
					InstallPolicy: updateutils.InstallPolicyAlways,
					TargetSHA256:  strings.Repeat("a", 64),
					TargetSize:    100,
					Full: updateutils.Artifact{
						URL:         "https://updates.example.com/v1/releases/2.2.0/assets/main.zst",
						Size:        50,
						SHA256:      strings.Repeat("b", 64),
						Compression: updateutils.ArtifactCompressionZstd,
					},
				}},
			},
		},
	}

	unsignedJSON, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := decodeAndVerifyManifest(unsignedJSON, "darwin-arm64-installer", pub, true); err == nil {
		t.Fatal("expected unsigned manifest to fail when signature is required")
	}
	if _, _, err := decodeAndVerifyManifest(unsignedJSON, "darwin-arm64-installer", "", true); err == nil {
		t.Fatal("expected missing public key to fail when signature is required")
	}

	sig, err := updateutils.SignManifest(&manifest, priv)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Signature = sig
	signedJSON, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}

	gotManifest, gotChannel, err := decodeAndVerifyManifest(signedJSON, "darwin-arm64-installer", pub, true)
	if err != nil {
		t.Fatalf("expected signed manifest to verify, got %v", err)
	}
	if gotManifest.Version != "2.2.0" || len(gotChannel.Files) != 1 {
		t.Fatalf("unexpected decoded manifest: %+v %+v", gotManifest, gotChannel)
	}
}
