package plugin

import (
	"os"
	"path/filepath"

	"lunabox/backend/utils/archiveutils"
)

func (p *Plugin) buildArchiveAPI() map[string]any {
	return map[string]any{
		"extract": p.fileOperation("archive.extract", func(source, targetDir string) (any, error) {
			extracted, err := archiveutils.ExtractArchive(source, targetDir)
			return map[string]any{"extracted": extracted}, err
		}),
		"zip": p.fileOperation("archive.zip", func(source, targetZip string) (any, error) {
			if err := checkCopyTarget(source, targetZip); err != nil {
				return nil, err
			}
			if err := os.MkdirAll(filepath.Dir(targetZip), 0o755); err != nil {
				return nil, err
			}
			size, err := archiveutils.ZipFileOrDirectory(source, targetZip)
			return map[string]any{"size": size}, err
		}),
	}
}
