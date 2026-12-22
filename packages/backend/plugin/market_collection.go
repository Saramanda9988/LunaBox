package plugin

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"

	umbra "github.com/Umbrae-Labs/umbra-sdk/umbra-go"
)

type collectionMember struct {
	ID, Version, File, SHA256 string
	Size                      uint64
}

// PreviewMarketCollection 下载市场合集，按详情页的成员顺序生成确认清单。
// Market 为空的成员只供展示，保留本地版本或跳过缺少兼容发布的成员。
func (m *Manager) PreviewMarketCollection(ctx context.Context, pack MarketCollection) ([]ZipInstallPreview, error) {
	client, err := m.marketClient()
	if err != nil {
		return nil, err
	}
	raw, err := client.DownloadCollection(ctx, pack.ID)
	if err != nil {
		return nil, err
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	files := make(map[string]*zip.File)
	for _, f := range z.File {
		if files[f.Name] != nil {
			return nil, fmt.Errorf("duplicate collection file %q", f.Name)
		}
		files[f.Name] = f
	}
	data, err := readCollectionFile(files["collection.json"], 1<<20)
	if err != nil {
		return nil, fmt.Errorf("collection.json: %w", err)
	}
	var manifest struct {
		Schema     int
		Market, ID string
		Plugins    []collectionMember
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("collection.json: %w", err)
	}
	if manifest.Schema != 1 || manifest.Market != "lunabox" || manifest.ID != pack.ID || len(manifest.Plugins) == 0 {
		return nil, errors.New("invalid market collection manifest")
	}

	members := make(map[string]collectionMember)
	var total uint64
	for _, member := range manifest.Plugins {
		if !pluginIDPattern.MatchString(member.ID) || members[member.ID].ID != "" ||
			member.Version == "" || !fs.ValidPath(member.File) || path.Dir(member.File) != "plugins" || strings.Contains(member.File, "\\") ||
			!strings.HasSuffix(member.File, ".zip") || member.Size == 0 || member.Size > 32<<20 {
			return nil, fmt.Errorf("invalid collection member %q", member.ID)
		}
		total += member.Size
		if total > 256<<20 {
			return nil, errors.New("collection size exceeds limit")
		}
		members[member.ID] = member
	}
	rev, err := client.FetchRevocations(ctx)
	if err != nil {
		return nil, err
	}
	previews := make([]ZipInstallPreview, 0, len(pack.Plugins))
	for _, item := range pack.Plugins {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		id := item.PluginKey
		member, found := members[id]
		delete(members, id)
		manifest := Manifest{ID: id, Name: item.Name, Version: member.Version, Author: item.Author}
		preview := ZipInstallPreview{
			Manifest:            manifest,
			DisplayName:         manifest.DisplayName(m.currentLanguage()),
			PlatformUnsupported: item.Available && !SupportsCurrentPlatform(item.Platforms),
		}
		if found && item.Available {
			// 合集清单只能用于检查完整性，安装依据来自独立的市场发布记录。
			data, err := readCollectionFile(files[member.File], int64(member.Size))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(data))
			if uint64(len(data)) != member.Size || !strings.EqualFold(digest, member.SHA256) {
				return nil, fmt.Errorf("%s: collection size or SHA-256 mismatch", id)
			}
			detail, err := client.GetPlugin(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
			// 只选择合集内的版本，确认后继续使用同一份 ZIP。
			versions := slices.DeleteFunc(detail.Versions, func(v umbra.MarketVersion) bool {
				return v.Version != member.Version
			})
			if selected := rev.SelectVersion(id, versions, m.marketHost()); selected != nil {
				v := selected.Version
				if v.Size != member.Size || !strings.EqualFold(v.SHA256, digest) {
					return nil, fmt.Errorf("%s: market size or SHA-256 mismatch", id)
				}
				preview = m.previewMarketRelease(detail, selected)
				if preview.Market != nil {
					preview.Market.archive = data
				}
			} else if len(versions) > 0 && !anyVersionSupportsPlatform(versions, umbra.CurrentMarketPlatform) {
				preview.PlatformUnsupported = true
			}
		}
		previews = append(previews, preview)
	}
	if len(members) != 0 {
		return nil, errors.New("collection membership changed; refresh and retry")
	}
	return previews, nil
}

func readCollectionFile(f *zip.File, maxSize int64) ([]byte, error) {
	if f == nil || !f.Mode().IsRegular() || f.UncompressedSize64 > uint64(maxSize) {
		return nil, errors.New("missing or invalid collection file")
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, maxSize+1))
}
