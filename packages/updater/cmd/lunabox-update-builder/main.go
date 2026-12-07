package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"lunabox/updater/updateutils"

	"github.com/klauspost/compress/zstd"
)

const patchPublishRatio = 0.80

type options struct {
	inputRoot           string
	previousRoot        string
	outputDir           string
	version             string
	previousVersion     string
	repository          string
	assetBaseURL        string
	eventURL            string
	platforms           string
	architectures       string
	darwinArchitectures string
	signingKeyEnv       string
	keygen              bool
}

var macOSRequiredFiles = []string{
	"Contents/MacOS/LunaBox",
	"Contents/Resources/bin/LunaBoxUpdater",
	"Contents/Resources/bin/lunacli",
	"Contents/Resources/bin/7zz",
	"Contents/Info.plist",
	"Contents/_CodeSignature/CodeResources",
}

type managedFileSpec struct {
	Path            string
	InstallerPolicy string
	PortablePolicy  string
}

var managedFileSpecs = []managedFileSpec{
	{Path: "LunaBox.exe", InstallerPolicy: updateutils.InstallPolicyAlways, PortablePolicy: updateutils.InstallPolicyAlways},
	{Path: "LunaBoxUpdater.exe", InstallerPolicy: updateutils.InstallPolicyAlways, PortablePolicy: updateutils.InstallPolicyAlways},
	{Path: "lunacli.exe", InstallerPolicy: updateutils.InstallPolicyIfPresent, PortablePolicy: updateutils.InstallPolicyAlways},
	{Path: "duckdb.dll", InstallerPolicy: updateutils.InstallPolicyAlways, PortablePolicy: updateutils.InstallPolicyAlways},
	{Path: "7z/7z.exe", InstallerPolicy: updateutils.InstallPolicyAlways, PortablePolicy: updateutils.InstallPolicyAlways},
	{Path: "7z/7z.dll", InstallerPolicy: updateutils.InstallPolicyAlways, PortablePolicy: updateutils.InstallPolicyAlways},
}

func main() {
	var opts options
	flag.StringVar(&opts.inputRoot, "input-root", "", "directory containing update-runtime artifacts")
	flag.StringVar(&opts.previousRoot, "previous-root", "", "directory containing previous full update assets")
	flag.StringVar(&opts.outputDir, "output", "", "release asset output directory")
	flag.StringVar(&opts.version, "version", "", "target version")
	flag.StringVar(&opts.previousVersion, "previous-version", "", "previous stable version")
	flag.StringVar(&opts.repository, "repository", "", "GitHub owner/repository")
	flag.StringVar(&opts.assetBaseURL, "asset-base-url", "", "HTTPS base URL for published update assets")
	flag.StringVar(&opts.eventURL, "event-url", "", "optional HTTPS endpoint for update telemetry")
	flag.StringVar(&opts.platforms, "platforms", "windows", "comma-separated platforms to publish (windows, darwin)")
	flag.StringVar(&opts.architectures, "architectures", "amd64,arm64", "comma-separated architectures to publish")
	flag.StringVar(&opts.darwinArchitectures, "darwin-architectures", "", "optional comma-separated macOS architectures (defaults to --architectures)")
	flag.StringVar(&opts.signingKeyEnv, "signing-key-env", "", "optional environment variable holding base64 Ed25519 signing private key")
	flag.BoolVar(&opts.keygen, "keygen", false, "generate an Ed25519 signing key pair and exit")
	flag.Parse()

	if opts.keygen {
		pub, priv, err := updateutils.GenerateSigningKeyPair()
		if err != nil {
			fmt.Fprintln(os.Stderr, "update asset builder:", err)
			os.Exit(1)
		}
		fmt.Printf("LUNABOX_UPDATE_SIGNING_PUBLIC_KEY=%s\n", pub)
		fmt.Printf("UPDATE_SIGNING_PRIVATE_KEY=%s\n", priv)
		return
	}

	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "update asset builder:", err)
		os.Exit(1)
	}
}

func run(opts options) error {
	if opts.inputRoot == "" || opts.outputDir == "" || opts.version == "" {
		return fmt.Errorf("--input-root, --output, and --version are required")
	}
	if strings.TrimSpace(opts.assetBaseURL) == "" && strings.TrimSpace(opts.repository) == "" {
		return fmt.Errorf("--asset-base-url or --repository is required")
	}
	if strings.TrimSpace(opts.assetBaseURL) != "" {
		parsedBaseURL, err := url.Parse(strings.TrimSpace(opts.assetBaseURL))
		if err != nil || parsedBaseURL.Scheme != "https" || parsedBaseURL.Host == "" {
			return fmt.Errorf("--asset-base-url must be an absolute HTTPS URL")
		}
	}
	if strings.TrimSpace(opts.eventURL) != "" {
		parsedEventURL, err := url.Parse(strings.TrimSpace(opts.eventURL))
		if err != nil || parsedEventURL.Scheme != "https" || parsedEventURL.Host == "" {
			return fmt.Errorf("--event-url must be an absolute HTTPS URL")
		}
	}
	if err := os.MkdirAll(opts.outputDir, 0755); err != nil {
		return err
	}

	manifest := updateutils.ReleaseManifest{
		SchemaVersion: updateutils.ManifestSchemaVersion,
		Version:       opts.version,
		EventURL:      strings.TrimSpace(opts.eventURL),
		Channels:      make(map[string]updateutils.ReleaseChannel),
	}
	platforms, err := parsePlatforms(opts.platforms)
	if err != nil {
		return err
	}
	architectures, err := parseArchitectures(opts.architectures)
	if err != nil {
		return err
	}
	darwinArchs := architectures
	if strings.TrimSpace(opts.darwinArchitectures) != "" {
		darwinArchs, err = parseArchitectures(opts.darwinArchitectures)
		if err != nil {
			return err
		}
	}

	for _, platform := range platforms {
		switch platform {
		case "windows":
			for _, arch := range architectures {
				for _, mode := range []string{"portable", "installer"} {
					channelName := fmt.Sprintf("windows-%s-%s", arch, mode)
					inputDir := filepath.Join(opts.inputRoot, fmt.Sprintf("update-runtime-%s-%s", opts.version, channelName))
					channel, err := buildChannel(opts, channelName, mode, inputDir)
					if err != nil {
						return fmt.Errorf("build channel %s: %w", channelName, err)
					}
					manifest.Channels[channelName] = channel
				}
			}
		case "darwin":
			for _, arch := range darwinArchs {
				channelName := fmt.Sprintf("darwin-%s-installer", arch)
				inputDir := filepath.Join(opts.inputRoot, fmt.Sprintf("update-runtime-%s-%s", opts.version, channelName))
				channel, err := buildMacOSChannel(opts, channelName, inputDir)
				if err != nil {
					return fmt.Errorf("build channel %s: %w", channelName, err)
				}
				manifest.Channels[channelName] = channel
			}
		}
	}

	channelNames := make([]string, 0, len(manifest.Channels))
	for name := range manifest.Channels {
		channelNames = append(channelNames, name)
	}
	sort.Strings(channelNames)
	for _, name := range channelNames {
		validated, err := manifest.Validate(name)
		if err != nil {
			return fmt.Errorf("validate generated channel %s: %w", name, err)
		}
		manifest.Channels[name] = validated
	}

	if envName := strings.TrimSpace(opts.signingKeyEnv); envName != "" {
		privateKey := strings.TrimSpace(os.Getenv(envName))
		if privateKey == "" {
			return fmt.Errorf("signing key environment variable %s is empty", envName)
		}
		sig, err := updateutils.SignManifest(&manifest, privateKey)
		if err != nil {
			return fmt.Errorf("sign update manifest: %w", err)
		}
		manifest.Signature = sig
		parsedPriv, err := updateutils.ParseSigningPrivateKey(privateKey)
		if err != nil {
			return fmt.Errorf("verify signing key: %w", err)
		}
		pubBytes := parsedPriv.Public().(ed25519.PublicKey)
		if err := updateutils.VerifyManifestSignature(&manifest, base64.StdEncoding.EncodeToString(pubBytes)); err != nil {
			return fmt.Errorf("self-verify manifest signature: %w", err)
		}
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	manifestPath := filepath.Join(opts.outputDir, fmt.Sprintf("LunaBox-%s-update-manifest.json", opts.version))
	if err := os.WriteFile(manifestPath, append(data, '\n'), 0644); err != nil {
		return err
	}
	fmt.Printf("generated %s with %d channels\n", manifestPath, len(manifest.Channels))
	return nil
}

func parsePlatforms(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return []string{"windows"}, nil
	}

	allowed := map[string]bool{"windows": true, "darwin": true}
	seen := make(map[string]bool)
	platforms := make([]string, 0, 2)
	for _, item := range strings.Split(value, ",") {
		platform := strings.ToLower(strings.TrimSpace(item))
		if !allowed[platform] {
			return nil, fmt.Errorf("unsupported platform %q", platform)
		}
		if seen[platform] {
			continue
		}
		seen[platform] = true
		platforms = append(platforms, platform)
	}
	return platforms, nil
}

func parseArchitectures(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return []string{"amd64", "arm64"}, nil
	}

	allowed := map[string]bool{"amd64": true, "arm64": true}
	seen := make(map[string]bool)
	architectures := make([]string, 0, 2)
	for _, item := range strings.Split(value, ",") {
		arch := strings.TrimSpace(item)
		if !allowed[arch] {
			return nil, fmt.Errorf("unsupported architecture %q", arch)
		}
		if seen[arch] {
			continue
		}
		seen[arch] = true
		architectures = append(architectures, arch)
	}
	return architectures, nil
}

func buildChannel(opts options, channelName string, mode string, inputDir string) (updateutils.ReleaseChannel, error) {
	if info, err := os.Stat(inputDir); err != nil || !info.IsDir() {
		return updateutils.ReleaseChannel{}, fmt.Errorf("runtime input directory not found: %s", inputDir)
	}

	channel := updateutils.ReleaseChannel{}
	for _, spec := range managedFileSpecs {
		sourcePath := filepath.Join(inputDir, filepath.FromSlash(spec.Path))
		info, err := os.Stat(sourcePath)
		if os.IsNotExist(err) {
			if spec.Path == "duckdb.dll" {
				continue
			}
			return updateutils.ReleaseChannel{}, fmt.Errorf("managed file is missing: %s", spec.Path)
		}
		if err != nil {
			return updateutils.ReleaseChannel{}, err
		}
		if info.IsDir() {
			return updateutils.ReleaseChannel{}, fmt.Errorf("managed path is a directory: %s", spec.Path)
		}

		targetSHA, targetSize, err := updateutils.FileSHA256(sourcePath)
		if err != nil {
			return updateutils.ReleaseChannel{}, err
		}
		assetBase := fmt.Sprintf("LunaBox-%s-%s-%s", opts.version, channelName, assetPathName(spec.Path))
		fullName := assetBase + ".zst"
		fullPath := filepath.Join(opts.outputDir, fullName)
		if err := compressFull(sourcePath, fullPath); err != nil {
			return updateutils.ReleaseChannel{}, fmt.Errorf("compress %s: %w", spec.Path, err)
		}
		fullSHA, fullSize, err := updateutils.FileSHA256(fullPath)
		if err != nil {
			return updateutils.ReleaseChannel{}, err
		}

		policy := spec.PortablePolicy
		if mode == "installer" {
			policy = spec.InstallerPolicy
		}
		releaseFile := updateutils.ReleaseFile{
			Path:          spec.Path,
			InstallPolicy: policy,
			TargetSHA256:  targetSHA,
			TargetSize:    targetSize,
			Full: updateutils.Artifact{
				URL:         assetURL(opts, fullName),
				Size:        fullSize,
				SHA256:      fullSHA,
				Compression: updateutils.ArtifactCompressionZstd,
			},
		}

		if spec.Path == updateutils.WindowsPrimaryExecutablePath && opts.previousVersion != "" && opts.previousRoot != "" {
			patch, patchErr := buildPatch(opts, channelName, spec.Path, sourcePath, fullSize)
			if patchErr != nil {
				fmt.Fprintf(os.Stderr, "skipping patch for %s: %v\n", channelName, patchErr)
			} else {
				releaseFile.Patch = patch
			}
		}
		channel.Files = append(channel.Files, releaseFile)
	}
	return channel, nil
}

func buildMacOSChannel(opts options, channelName string, inputDir string) (updateutils.ReleaseChannel, error) {
	if info, err := os.Stat(inputDir); err != nil || !info.IsDir() {
		return updateutils.ReleaseChannel{}, fmt.Errorf("runtime input directory not found: %s", inputDir)
	}
	contentsDir := filepath.Join(inputDir, "Contents")
	if info, err := os.Stat(contentsDir); err != nil || !info.IsDir() {
		return updateutils.ReleaseChannel{}, fmt.Errorf("macOS bundle Contents directory not found in %s", inputDir)
	}

	var managedRelPaths []string
	seenLower := make(map[string]struct{})
	err := filepath.WalkDir(contentsDir, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("unexpected symlink inside macOS bundle: %s", current)
		}
		rel, err := filepath.Rel(inputDir, current)
		if err != nil {
			return err
		}
		normalized, err := updateutils.NormalizeManagedPath(rel)
		if err != nil {
			return fmt.Errorf("macOS bundle contains unmanaged file %s: %w", rel, err)
		}
		if !updateutils.IsMacOSManagedPath(normalized) {
			return fmt.Errorf("macOS bundle file %s is not a macOS managed path", normalized)
		}
		managedRelPaths = append(managedRelPaths, normalized)
		seenLower[strings.ToLower(normalized)] = struct{}{}
		return nil
	})
	if err != nil {
		return updateutils.ReleaseChannel{}, err
	}
	for _, required := range macOSRequiredFiles {
		if _, ok := seenLower[strings.ToLower(required)]; !ok {
			return updateutils.ReleaseChannel{}, fmt.Errorf("macOS bundle is missing required file: %s", required)
		}
	}
	sort.Strings(managedRelPaths)

	channel := updateutils.ReleaseChannel{}
	for _, managedPath := range managedRelPaths {
		sourcePath := filepath.Join(inputDir, filepath.FromSlash(managedPath))
		targetSHA, targetSize, err := updateutils.FileSHA256(sourcePath)
		if err != nil {
			return updateutils.ReleaseChannel{}, err
		}
		assetBase := fmt.Sprintf("LunaBox-%s-%s-%s", opts.version, channelName, assetPathName(managedPath))
		fullName := assetBase + ".zst"
		fullPath := filepath.Join(opts.outputDir, fullName)
		if err := compressFull(sourcePath, fullPath); err != nil {
			return updateutils.ReleaseChannel{}, fmt.Errorf("compress %s: %w", managedPath, err)
		}
		fullSHA, fullSize, err := updateutils.FileSHA256(fullPath)
		if err != nil {
			return updateutils.ReleaseChannel{}, err
		}
		releaseFile := updateutils.ReleaseFile{
			Path:          managedPath,
			InstallPolicy: updateutils.InstallPolicyAlways,
			TargetSHA256:  targetSHA,
			TargetSize:    targetSize,
			Full: updateutils.Artifact{
				URL:         assetURL(opts, fullName),
				Size:        fullSize,
				SHA256:      fullSHA,
				Compression: updateutils.ArtifactCompressionZstd,
			},
		}
		if strings.EqualFold(managedPath, updateutils.MacOSPrimaryExecutablePath) && opts.previousVersion != "" && opts.previousRoot != "" {
			patch, patchErr := buildPatch(opts, channelName, managedPath, sourcePath, fullSize)
			if patchErr != nil {
				fmt.Fprintf(os.Stderr, "skipping patch for %s: %v\n", channelName, patchErr)
			} else {
				releaseFile.Patch = patch
			}
		}
		channel.Files = append(channel.Files, releaseFile)
	}
	return channel, nil
}

func buildPatch(opts options, channelName string, managedPath string, targetPath string, fullSize int64) (*updateutils.PatchArtifact, error) {
	assetPart := assetPathName(managedPath)
	previousFullName := fmt.Sprintf(
		"LunaBox-%s-%s-%s.zst",
		opts.previousVersion,
		channelName,
		assetPart,
	)
	previousFullPath, err := findFileRecursively(opts.previousRoot, previousFullName)
	if err != nil {
		return nil, err
	}
	tempDir, err := os.MkdirTemp("", "lunabox-update-base-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tempDir)
	previousExe := filepath.Join(tempDir, "previous-binary")
	if err := decompressFull(previousFullPath, previousExe); err != nil {
		return nil, fmt.Errorf("decompress previous executable: %w", err)
	}
	sourceSHA, sourceSize, err := updateutils.FileSHA256(previousExe)
	if err != nil {
		return nil, err
	}

	patchName := fmt.Sprintf(
		"LunaBox-%s-%s-%s-from-%s.zsdiff",
		opts.version,
		channelName,
		assetPart,
		opts.previousVersion,
	)
	patchPath := filepath.Join(opts.outputDir, patchName)
	args := []string{"--patch-from", previousExe, "--single-thread", "-19", "--force", "-o", patchPath}
	windowLog := highBit(uint64(sourceSize)) + 1
	if windowLog >= 27 {
		if windowLog > 30 {
			return nil, fmt.Errorf("source executable is too large for zstd patching")
		}
		args = append(args, fmt.Sprintf("--long=%d", windowLog))
	}
	args = append(args, targetPath)
	command := exec.Command("zstd", args...)
	if output, err := command.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("zstd --patch-from failed: %s: %w", strings.TrimSpace(string(output)), err)
	}
	verifiedTarget := filepath.Join(tempDir, "verified-binary")
	if err := updateutils.ReconstructZstdPatch(previousExe, patchPath, verifiedTarget); err != nil {
		_ = os.Remove(patchPath)
		return nil, fmt.Errorf("verify generated patch reconstruction: %w", err)
	}
	verifiedSHA, verifiedSize, err := updateutils.FileSHA256(verifiedTarget)
	if err != nil {
		_ = os.Remove(patchPath)
		return nil, err
	}
	targetSHA, targetSize, err := updateutils.FileSHA256(targetPath)
	if err != nil {
		_ = os.Remove(patchPath)
		return nil, err
	}
	if verifiedSize != targetSize || !strings.EqualFold(verifiedSHA, targetSHA) {
		_ = os.Remove(patchPath)
		return nil, fmt.Errorf("generated patch does not reconstruct the target executable")
	}
	patchSHA, patchSize, err := updateutils.FileSHA256(patchPath)
	if err != nil {
		return nil, err
	}
	if float64(patchSize) >= float64(fullSize)*patchPublishRatio {
		_ = os.Remove(patchPath)
		return nil, fmt.Errorf("patch is not beneficial (%d bytes vs %d-byte full asset)", patchSize, fullSize)
	}
	return &updateutils.PatchArtifact{
		Artifact: updateutils.Artifact{
			URL:         assetURL(opts, patchName),
			Size:        patchSize,
			SHA256:      patchSHA,
			Compression: updateutils.ArtifactCompressionZstd,
		},
		SourceVersion: opts.previousVersion,
		SourceSHA256:  sourceSHA,
	}, nil
}

func compressFull(sourcePath string, destinationPath string) error {
	input, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(destinationPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	encoder, err := zstd.NewWriter(output, zstd.WithEncoderLevel(zstd.SpeedBetterCompression), zstd.WithEncoderCRC(true))
	if err != nil {
		_ = output.Close()
		return err
	}
	_, copyErr := io.Copy(encoder, input)
	closeEncoderErr := encoder.Close()
	closeOutputErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeEncoderErr != nil {
		return closeEncoderErr
	}
	return closeOutputErr
}

func decompressFull(sourcePath string, destinationPath string) error {
	input, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer input.Close()
	decoder, err := zstd.NewReader(input, zstd.WithDecoderLowmem(true))
	if err != nil {
		return err
	}
	defer decoder.Close()
	output, err := os.OpenFile(destinationPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, decoder)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func findFileRecursively(root string, name string) (string, error) {
	var match string
	err := filepath.WalkDir(root, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && entry.Name() == name {
			match = current
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if match == "" {
		return "", fmt.Errorf("previous full asset not found: %s", name)
	}
	return match, nil
}

func releaseURL(repository string, version string, fileName string) string {
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", strings.Trim(repository, "/"), strings.TrimPrefix(version, "v"), fileName)
}

func assetURL(opts options, fileName string) string {
	if strings.TrimSpace(opts.assetBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(opts.assetBaseURL), "/") + "/" + fileName
	}
	return releaseURL(opts.repository, opts.version, fileName)
}

func assetPathName(managedPath string) string {
	return strings.NewReplacer("/", "_", "\\", "_").Replace(managedPath)
}

func highBit(value uint64) int {
	count := 0
	value >>= 1
	for value > 0 {
		value >>= 1
		count++
	}
	return count
}
