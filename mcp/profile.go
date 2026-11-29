package mcp

import (
	"fmt"
	"os"
	"strings"
)

// Profile 决定注册哪些工具组。工具定义会随每次请求重新注入上下文，
// 120 个工具约 12k token，因此按域拆开，由使用方按需挂载。
type Profile string

const (
	// ProfileLocal 本地节点：状态、网络、Peer、配置、健康、Moon、本地控制器
	ProfileLocal Profile = "local"
	// ProfileCentral Central v1 云端 API
	ProfileCentral Profile = "central"
	// ProfileCentralV2 Central v2 云端 API（收敛后的意图工具）
	ProfileCentralV2 Profile = "central-v2"
	// ProfileAll 全部注册（默认，兼容旧行为）
	ProfileAll Profile = "all"
)

// ProfileEnvVar 环境变量名，用于在不改命令行的前提下选择 profile
const ProfileEnvVar = "ZT_PROFILE"

// ParseProfile 解析 profile 名称，空值或 all 返回 ProfileAll
func ParseProfile(name string) (Profile, error) {
	switch Profile(strings.ToLower(strings.TrimSpace(name))) {
	case "", ProfileAll:
		return ProfileAll, nil
	case ProfileLocal:
		return ProfileLocal, nil
	case ProfileCentral:
		return ProfileCentral, nil
	case ProfileCentralV2:
		return ProfileCentralV2, nil
	default:
		return "", fmt.Errorf("未知的 profile %q，可选：local / central / central-v2 / all", name)
	}
}

// ProfileFromEnv 从 ZT_PROFILE 环境变量读取 profile，未设置时返回 ProfileAll
func ProfileFromEnv() Profile {
	p, err := ParseProfile(os.Getenv(ProfileEnvVar))
	if err != nil {
		return ProfileAll
	}
	return p
}

// WithProfile 限定注册的工具组
func WithProfile(p Profile) Option {
	return func(s *Server) {
		s.profile = p
	}
}

// wants 判断当前 profile 是否包含某组工具
func (s *Server) wants(group Profile) bool {
	if s.profile == ProfileAll {
		return true
	}
	return s.profile == group
}
