package client

import (
	"encoding/json"
	"net/http"
)

// MoonService  Moon（根服务器）管理服务接口。
// 覆盖本地 Service API 的 /moon 端点。
type MoonService interface {
	// List 列出已加入的 Moon
	List() ([]Moon, error)
	// Get 获取指定 Moon 详情
	Get(moonID string) (*Moon, error)
	// Orbit 加入（ orbiting ）指定 Moon
	Orbit(moonID string, seed string) (*Moon, error)
	// Deorbit 离开指定 Moon
	Deorbit(moonID string) error
}

type moonService struct {
	client *client
}

// Moon 根服务器信息
type Moon struct {
	ID         string     `json:"id"`
	Timestamp  int64      `json:"timestamp"`
	Signature  string     `json:"signature"`
	Updates    int        `json:"updates"`
	Roots      []MoonRoot `json:"roots"`
	SigningKey string     `json:"signingKey"`
	Accepting  bool       `json:"accepting"`
}

// MoonRoot Moon 中的根服务器端点
type MoonRoot struct {
	Identity        string   `json:"identity"`
	StableEndpoints []string `json:"stableEndpoints"`
	Path            string   `json:"path"`
}

// List 列出已加入的 Moon
func (s *moonService) List() ([]Moon, error) {
	data, err := s.client.do(http.MethodGet, "/moon", nil)
	if err != nil {
		return nil, err
	}

	var moons []Moon
	if err := json.Unmarshal(data, &moons); err != nil {
		return nil, err
	}
	return moons, nil
}

// Get 获取 Moon 详情
func (s *moonService) Get(moonID string) (*Moon, error) {
	data, err := s.client.do(http.MethodGet, "/moon/"+moonID, nil)
	if err != nil {
		return nil, err
	}

	var moon Moon
	if err := json.Unmarshal(data, &moon); err != nil {
		return nil, err
	}
	return &moon, nil
}

// Orbit 加入 Moon，seed 为种子节点地址
func (s *moonService) Orbit(moonID string, seed string) (*Moon, error) {
	body := map[string]string{"seed": seed}
	data, err := s.client.doJSON(http.MethodPost, "/moon/"+moonID, body)
	if err != nil {
		return nil, err
	}

	var moon Moon
	if err := json.Unmarshal(data, &moon); err != nil {
		return nil, err
	}
	return &moon, nil
}

// Deorbit 离开 Moon
func (s *moonService) Deorbit(moonID string) error {
	_, err := s.client.do(http.MethodDelete, "/moon/"+moonID, nil)
	return err
}
