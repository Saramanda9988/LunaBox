package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"lunabox/backend/appconf"
)

var supportedAccountProviders = []string{"bangumi", "hikarinagi", "kungal", "vndb"}

type pluginAccountInfo struct {
	Provider             string `json:"provider"`
	Authorized           bool   `json:"authorized"`
	NeedsReauthorization bool   `json:"needs_reauthorization"`
	LegacyToken          bool   `json:"legacy_token,omitempty"`
	UserID               string `json:"user_id,omitempty"`
	Username             string `json:"username,omitempty"`
	AvatarURL            string `json:"avatar_url,omitempty"`
	AccessTokenExpiresAt string `json:"access_token_expires_at,omitempty"`
	LastError            string `json:"last_error,omitempty"`
}

type pluginAccountTokenOptions struct {
	ForceRefresh         bool `json:"forceRefresh"`
	AllowCatalogFallback bool `json:"allowCatalogFallback"`
}

type pluginAccountTokenResult struct {
	Provider             string `json:"provider"`
	Authorized           bool   `json:"authorized"`
	AccessToken          string `json:"access_token"`
	TokenType            string `json:"token_type"`
	Authorization        string `json:"authorization"`
	AccessTokenExpiresAt string `json:"access_token_expires_at,omitempty"`
}

// buildAccountsAPI 构建 ctx.accounts：向插件暴露已配置站点的授权状态、用户信息与托管访问令牌。
// 宿主不向插件暴露 OAuth 客户端密钥与 refresh token，刷新由宿主统一完成。
func (p *Plugin) buildAccountsAPI() map[string]any {
	return map[string]any{
		"list": p.asyncNative("accounts.list", func(_ context.Context, _ []json.RawMessage) (any, error) {
			items := make([]pluginAccountInfo, 0, len(supportedAccountProviders))
			for _, provider := range supportedAccountProviders {
				info, err := p.getAccountInfo(provider)
				if err != nil {
					return nil, err
				}
				items = append(items, info)
			}
			return items, nil
		}),
		"get": p.asyncNative("accounts.get", func(_ context.Context, args []json.RawMessage) (any, error) {
			var provider string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &provider)
			}
			return p.getAccountInfo(provider)
		}),
		"getToken": p.asyncNative("accounts.getToken", func(ctx context.Context, args []json.RawMessage) (any, error) {
			var provider string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &provider)
			}
			var opts pluginAccountTokenOptions
			if len(args) > 1 && len(args[1]) > 0 && string(args[1]) != "null" {
				_ = json.Unmarshal(args[1], &opts)
			}
			return p.getAccountToken(ctx, provider, opts)
		}),
	}
}

func normalizeAccountProvider(raw string) (string, error) {
	p := strings.ToLower(strings.TrimSpace(raw))
	switch p {
	case "bangumi", "hikarinagi", "kungal", "vndb":
		return p, nil
	default:
		return "", fmt.Errorf("不支持的账号平台 %q（支持: bangumi, hikarinagi, kungal, vndb）", raw)
	}
}

func (p *Plugin) currentAppConfigSnapshot() *appconf.AppConfig {
	deps := p.manager.deps
	if deps.ConfigService != nil {
		if cfg, err := deps.ConfigService.GetAppConfig(); err == nil {
			return &cfg
		}
	}
	if deps.Config != nil {
		copyCfg := *deps.Config
		return &copyCfg
	}
	return nil
}

func (p *Plugin) getAccountInfo(rawProvider string) (pluginAccountInfo, error) {
	provider, err := normalizeAccountProvider(rawProvider)
	if err != nil {
		return pluginAccountInfo{}, err
	}
	deps := p.manager.deps
	cfg := p.currentAppConfigSnapshot()

	switch provider {
	case "bangumi":
		if deps.Bangumi != nil {
			st, err := deps.Bangumi.GetAuthStatus()
			if err != nil {
				return pluginAccountInfo{}, err
			}
			return pluginAccountInfo{
				Provider:             provider,
				Authorized:           st.Authorized,
				NeedsReauthorization: st.NeedsReauthorization,
				LegacyToken:          st.LegacyToken,
				UserID:               st.UserID,
				Username:             st.Username,
				AvatarURL:            st.AvatarURL,
				AccessTokenExpiresAt: st.AccessTokenExpiresAt,
				LastError:            st.LastError,
			}, nil
		}
		if cfg == nil {
			return pluginAccountInfo{Provider: provider}, nil
		}
		access := strings.TrimSpace(cfg.BangumiAccessToken)
		refresh := strings.TrimSpace(cfg.BangumiRefreshToken)
		lastErr := strings.TrimSpace(cfg.BangumiAuthError)
		return pluginAccountInfo{
			Provider:             provider,
			Authorized:           access != "" || refresh != "",
			NeedsReauthorization: access == "" && refresh == "" && lastErr != "",
			LegacyToken:          access != "" && refresh == "",
			UserID:               strings.TrimSpace(cfg.BangumiAuthorizedUserID),
			Username:             strings.TrimSpace(cfg.BangumiAuthorizedUsername),
			AvatarURL:            strings.TrimSpace(cfg.BangumiAuthorizedAvatarURL),
			AccessTokenExpiresAt: strings.TrimSpace(cfg.BangumiTokenExpiresAt),
			LastError:            lastErr,
		}, nil

	case "hikarinagi":
		if deps.Hikarinagi != nil {
			st, err := deps.Hikarinagi.GetAuthStatus()
			if err != nil {
				return pluginAccountInfo{}, err
			}
			return pluginAccountInfo{
				Provider:             provider,
				Authorized:           st.Authorized,
				NeedsReauthorization: st.NeedsReauthorization,
				UserID:               st.UserID,
				Username:             st.Username,
				AvatarURL:            st.AvatarURL,
				AccessTokenExpiresAt: st.AccessTokenExpiresAt,
				LastError:            st.LastError,
			}, nil
		}
		if cfg == nil {
			return pluginAccountInfo{Provider: provider}, nil
		}
		access := strings.TrimSpace(cfg.HikarinagiAccessToken)
		refresh := strings.TrimSpace(cfg.HikarinagiRefreshToken)
		lastErr := strings.TrimSpace(cfg.HikarinagiAuthError)
		return pluginAccountInfo{
			Provider:             provider,
			Authorized:           access != "" || refresh != "",
			NeedsReauthorization: access == "" && refresh == "" && lastErr != "",
			UserID:               strings.TrimSpace(cfg.HikarinagiAuthorizedUserID),
			Username:             strings.TrimSpace(cfg.HikarinagiAuthorizedUsername),
			AvatarURL:            strings.TrimSpace(cfg.HikarinagiAuthorizedAvatarURL),
			AccessTokenExpiresAt: strings.TrimSpace(cfg.HikarinagiTokenExpiresAt),
			LastError:            lastErr,
		}, nil

	case "kungal":
		if deps.Kungal != nil {
			st, err := deps.Kungal.GetAuthStatus()
			if err != nil {
				return pluginAccountInfo{}, err
			}
			return pluginAccountInfo{
				Provider:             provider,
				Authorized:           st.Authorized,
				NeedsReauthorization: st.NeedsReauthorization,
				UserID:               st.UserID,
				Username:             st.Username,
				AvatarURL:            st.AvatarURL,
				AccessTokenExpiresAt: st.AccessTokenExpiresAt,
				LastError:            st.LastError,
			}, nil
		}
		if cfg == nil {
			return pluginAccountInfo{Provider: provider}, nil
		}
		access := strings.TrimSpace(cfg.KungalAccessToken)
		refresh := strings.TrimSpace(cfg.KungalRefreshToken)
		lastErr := strings.TrimSpace(cfg.KungalAuthError)
		return pluginAccountInfo{
			Provider:             provider,
			Authorized:           access != "" || refresh != "",
			NeedsReauthorization: access == "" && refresh == "" && lastErr != "",
			UserID:               strings.TrimSpace(cfg.KungalAuthorizedUserID),
			Username:             strings.TrimSpace(cfg.KungalAuthorizedUsername),
			AvatarURL:            strings.TrimSpace(cfg.KungalAuthorizedAvatarURL),
			AccessTokenExpiresAt: strings.TrimSpace(cfg.KungalTokenExpiresAt),
			LastError:            lastErr,
		}, nil

	case "vndb":
		token := ""
		if cfg != nil {
			token = strings.TrimSpace(cfg.VNDBAccessToken)
		}
		return pluginAccountInfo{
			Provider:   provider,
			Authorized: token != "",
		}, nil
	}

	return pluginAccountInfo{Provider: provider}, nil
}

func (p *Plugin) getAccountToken(ctx context.Context, rawProvider string, opts pluginAccountTokenOptions) (pluginAccountTokenResult, error) {
	provider, err := normalizeAccountProvider(rawProvider)
	if err != nil {
		return pluginAccountTokenResult{}, err
	}
	empty := pluginAccountTokenResult{Provider: provider}
	info, err := p.getAccountInfo(provider)
	if err != nil {
		return pluginAccountTokenResult{}, err
	}
	deps := p.manager.deps

	switch provider {
	case "bangumi":
		if !opts.ForceRefresh && !info.Authorized {
			return empty, nil
		}
		var token string
		if deps.Bangumi != nil {
			token, err = deps.Bangumi.GetAccessToken(ctx, opts.ForceRefresh)
			if err != nil {
				return pluginAccountTokenResult{}, err
			}
		} else if !opts.ForceRefresh {
			if cfg := p.currentAppConfigSnapshot(); cfg != nil {
				token = strings.TrimSpace(cfg.BangumiAccessToken)
			}
		} else {
			return pluginAccountTokenResult{}, fmt.Errorf("BangumiService 未初始化，无法刷新令牌")
		}
		token = strings.TrimSpace(token)
		if token == "" {
			return empty, nil
		}
		refreshedInfo, _ := p.getAccountInfo(provider)
		return pluginAccountTokenResult{
			Provider:             provider,
			Authorized:           true,
			AccessToken:          token,
			TokenType:            "Bearer",
			Authorization:        "Bearer " + token,
			AccessTokenExpiresAt: refreshedInfo.AccessTokenExpiresAt,
		}, nil

	case "hikarinagi":
		if !opts.ForceRefresh && !info.Authorized {
			if opts.AllowCatalogFallback && deps.Hikarinagi != nil {
				token, catErr := deps.Hikarinagi.GetCatalogAccessToken(ctx)
				token = strings.TrimSpace(token)
				if catErr == nil && token != "" {
					return pluginAccountTokenResult{
						Provider:      provider,
						Authorized:    false,
						AccessToken:   token,
						TokenType:     "Bearer",
						Authorization: "Bearer " + token,
					}, nil
				}
			}
			return empty, nil
		}
		var token string
		if deps.Hikarinagi != nil {
			token, err = deps.Hikarinagi.GetAccessToken(ctx, opts.ForceRefresh)
			if err != nil {
				return pluginAccountTokenResult{}, err
			}
		} else if !opts.ForceRefresh {
			if cfg := p.currentAppConfigSnapshot(); cfg != nil {
				token = strings.TrimSpace(cfg.HikarinagiAccessToken)
			}
		} else {
			return pluginAccountTokenResult{}, fmt.Errorf("HikarinagiService 未初始化，无法刷新令牌")
		}
		token = strings.TrimSpace(token)
		if token == "" {
			return empty, nil
		}
		refreshedInfo, _ := p.getAccountInfo(provider)
		return pluginAccountTokenResult{
			Provider:             provider,
			Authorized:           true,
			AccessToken:          token,
			TokenType:            "Bearer",
			Authorization:        "Bearer " + token,
			AccessTokenExpiresAt: refreshedInfo.AccessTokenExpiresAt,
		}, nil

	case "kungal":
		if !opts.ForceRefresh && !info.Authorized {
			return empty, nil
		}
		var token string
		if deps.Kungal != nil {
			token, err = deps.Kungal.GetAccessToken(ctx, opts.ForceRefresh)
			if err != nil {
				return pluginAccountTokenResult{}, err
			}
		} else if !opts.ForceRefresh {
			if cfg := p.currentAppConfigSnapshot(); cfg != nil {
				token = strings.TrimSpace(cfg.KungalAccessToken)
			}
		} else {
			return pluginAccountTokenResult{}, fmt.Errorf("KungalService 未初始化，无法刷新令牌")
		}
		token = strings.TrimSpace(token)
		if token == "" {
			return empty, nil
		}
		refreshedInfo, _ := p.getAccountInfo(provider)
		return pluginAccountTokenResult{
			Provider:             provider,
			Authorized:           true,
			AccessToken:          token,
			TokenType:            "Bearer",
			Authorization:        "Bearer " + token,
			AccessTokenExpiresAt: refreshedInfo.AccessTokenExpiresAt,
		}, nil

	case "vndb":
		token := ""
		if cfg := p.currentAppConfigSnapshot(); cfg != nil {
			token = strings.TrimSpace(cfg.VNDBAccessToken)
		}
		if token == "" {
			return empty, nil
		}
		return pluginAccountTokenResult{
			Provider:      provider,
			Authorized:    true,
			AccessToken:   token,
			TokenType:     "Token",
			Authorization: "Token " + token,
		}, nil
	}

	return empty, nil
}
