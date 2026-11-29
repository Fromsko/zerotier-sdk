package client

import (
	"encoding/json"
	"net/http"
)

// SystemService 节点系统信息与配置服务接口。
// 覆盖本地 Service API 中 /config、/config/settings、/health 三个端点。
type SystemService interface {
	// Config 获取本地配置（local.conf 的内容）
	Config() (map[string]interface{}, error)
	// UpdateSettings 更新本地配置的 settings 段
	UpdateSettings(settings map[string]interface{}) error
	// Health 获取节点健康状态（不含地址等敏感信息，适合探活）
	Health() (*HealthStatus, error)
}

type systemService struct {
	client *client
}

// HealthStatus 节点健康状态
type HealthStatus struct {
	Clock        int64  `json:"clock"`
	Online       bool   `json:"online"`
	Version      string `json:"version"`
	VersionBuild int    `json:"versionBuild"`
	VersionMajor int    `json:"versionMajor"`
	VersionMinor int    `json:"versionMinor"`
	VersionRev   int    `json:"versionRev"`
}

// Config 获取本地配置
func (s *systemService) Config() (map[string]interface{}, error) {
	data, err := s.client.do(http.MethodGet, "/config", nil)
	if err != nil {
		return nil, err
	}

	var cfg map[string]interface{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// UpdateSettings 更新本地配置的 settings 段
func (s *systemService) UpdateSettings(settings map[string]interface{}) error {
	body := map[string]interface{}{"settings": settings}
	_, err := s.client.doJSON(http.MethodPost, "/config/settings", body)
	return err
}

// Health 获取节点健康状态
func (s *systemService) Health() (*HealthStatus, error) {
	data, err := s.client.do(http.MethodGet, "/health", nil)
	if err != nil {
		return nil, err
	}

	var health HealthStatus
	if err := json.Unmarshal(data, &health); err != nil {
		return nil, err
	}
	return &health, nil
}
