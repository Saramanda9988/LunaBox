package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MoeForge/moejs"
)

// ─────────────────────────── ctx.http.uploadFile / downloadFile ───────────────────────────

func flattenHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, vals := range h {
		out[strings.ToLower(k)] = strings.Join(vals, ", ")
	}
	return out
}

func (p *Plugin) httpUploadFileNative() moejs.NativeFunc {
	return p.asyncNative("http.uploadFile", func(ctx context.Context, args []json.RawMessage) (any, error) {
		var targetURL string
		if len(args) > 0 {
			_ = json.Unmarshal(args[0], &targetURL)
		}
		targetURL = strings.TrimSpace(targetURL)
		if targetURL == "" {
			return nil, errors.New("http.uploadFile 需要 URL")
		}
		var opts struct {
			FilePath    string            `json:"filePath"`
			Method      string            `json:"method"`
			Headers     map[string]string `json:"headers"`
			ContentType string            `json:"contentType"`
			Offset      int64             `json:"offset"`
			Length      int64             `json:"length"`
			TimeoutMs   int64             `json:"timeoutMs"`
		}
		if len(args) > 1 && len(args[1]) > 0 {
			if err := json.Unmarshal(args[1], &opts); err != nil {
				return nil, fmt.Errorf("解析 uploadFile 参数失败: %w", err)
			}
		}
		if strings.TrimSpace(opts.FilePath) == "" {
			return nil, errors.New("http.uploadFile 需要 filePath")
		}
		method := strings.ToUpper(strings.TrimSpace(opts.Method))
		if method == "" {
			method = http.MethodPut
		}
		timeout := defaultCloudDataTimeout
		if opts.TimeoutMs > 0 {
			timeout = min(time.Duration(opts.TimeoutMs)*time.Millisecond, maxCloudCallTimeout)
		}
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		f, err := os.Open(opts.FilePath)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return nil, err
		}
		fileSize := fi.Size()
		if opts.Offset < 0 || opts.Offset > fileSize {
			return nil, fmt.Errorf("offset %d 超出文件大小 %d", opts.Offset, fileSize)
		}

		var body io.Reader
		var contentLen int64
		if opts.Offset > 0 || opts.Length > 0 {
			readLen := fileSize - opts.Offset
			if opts.Length > 0 && opts.Length < readLen {
				readLen = opts.Length
			}
			contentLen = readLen
			if readLen == 0 {
				body = http.NoBody
			} else {
				body = io.NopCloser(io.NewSectionReader(f, opts.Offset, readLen))
			}
		} else {
			contentLen = fileSize
			if fileSize == 0 {
				body = http.NoBody
			} else {
				body = f
			}
		}

		req, err := http.NewRequestWithContext(reqCtx, method, targetURL, body)
		if err != nil {
			return nil, err
		}
		req.ContentLength = contentLen
		if opts.ContentType != "" {
			req.Header.Set("Content-Type", opts.ContentType)
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}

		client := p.manager.newPluginHTTPClient(0)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPFileRespBody))
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"status":  resp.StatusCode,
			"ok":      resp.StatusCode >= 200 && resp.StatusCode < 300,
			"headers": flattenHeaders(resp.Header),
			"body":    string(respBody),
		}, nil
	})
}

func (p *Plugin) httpDownloadFileNative() moejs.NativeFunc {
	return p.asyncNative("http.downloadFile", func(ctx context.Context, args []json.RawMessage) (any, error) {
		var targetURL string
		if len(args) > 0 {
			_ = json.Unmarshal(args[0], &targetURL)
		}
		targetURL = strings.TrimSpace(targetURL)
		if targetURL == "" {
			return nil, errors.New("http.downloadFile 需要 URL")
		}
		var opts struct {
			FilePath  string            `json:"filePath"`
			Method    string            `json:"method"`
			Headers   map[string]string `json:"headers"`
			Body      string            `json:"body"`
			TimeoutMs int64             `json:"timeoutMs"`
		}
		if len(args) > 1 && len(args[1]) > 0 {
			if err := json.Unmarshal(args[1], &opts); err != nil {
				return nil, fmt.Errorf("解析 downloadFile 参数失败: %w", err)
			}
		}
		if strings.TrimSpace(opts.FilePath) == "" {
			return nil, errors.New("http.downloadFile 需要 filePath")
		}
		method := strings.ToUpper(strings.TrimSpace(opts.Method))
		if method == "" {
			method = http.MethodGet
		}
		timeout := defaultCloudDataTimeout
		if opts.TimeoutMs > 0 {
			timeout = min(time.Duration(opts.TimeoutMs)*time.Millisecond, maxCloudCallTimeout)
		}
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		var reqBody io.Reader
		if opts.Body != "" {
			reqBody = strings.NewReader(opts.Body)
		}
		req, err := http.NewRequestWithContext(reqCtx, method, targetURL, reqBody)
		if err != nil {
			return nil, err
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}

		client := p.manager.newPluginHTTPClient(0)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		hdrs := flattenHeaders(resp.Header)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
			return map[string]any{
				"status":       resp.StatusCode,
				"ok":           false,
				"headers":      hdrs,
				"bytesWritten": 0,
				"body":         string(errBody),
			}, nil
		}

		dir := filepath.Dir(opts.FilePath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		tmp, err := os.CreateTemp(dir, ".lunabox-dl-*")
		if err != nil {
			return nil, err
		}
		tmpPath := tmp.Name()
		n, copyErr := io.Copy(tmp, resp.Body)
		closeErr := tmp.Close()
		if copyErr != nil {
			_ = os.Remove(tmpPath)
			return nil, copyErr
		}
		if closeErr != nil {
			_ = os.Remove(tmpPath)
			return nil, closeErr
		}
		if err := os.Rename(tmpPath, opts.FilePath); err != nil {
			_ = os.Remove(tmpPath)
			return nil, err
		}

		return map[string]any{
			"status":       resp.StatusCode,
			"ok":           true,
			"headers":      hdrs,
			"bytesWritten": n,
			"body":         "",
		}, nil
	})
}
