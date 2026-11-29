// ZeroTier MCP 服务入口
//
// 工具按域分组，用 ZT_PROFILE 选择注册哪组，避免一次注入全部定义：
//
//	local       本地节点：状态、网络、Peer、配置、健康、Moon、本地控制器
//	central      Central v1 云端 API（需 ZT_CENTRAL_TOKEN）
//	central-v2   Central v2 云端 API（需 ZT_CENTRAL_V2_TOKEN）
//	all         全部注册（默认，兼容旧行为）
package main

import (
	"flag"
	"log"
	"os"

	"github.com/fromsko/zerotier-sdk"
	ztmcp "github.com/fromsko/zerotier-sdk/mcp"
)

func main() {
	profile := flag.String("profile", "", "工具组：local / central / central-v2 / all（也可用 ZT_PROFILE 环境变量）")
	flag.Parse()

	// 命令行优先，未指定时读环境变量，都未指定则为 all
	profileName := *profile
	if profileName == "" {
		profileName = os.Getenv(ztmcp.ProfileEnvVar)
	}
	p, err := ztmcp.ParseProfile(profileName)
	if err != nil {
		log.Fatalf("%v", err)
	}

	// 从环境变量获取 Central API Token
	token := os.Getenv("ZT_CENTRAL_TOKEN")
	localClientToken := os.Getenv("ZT_LOCAL_TOKEN")
	var opts []ztmcp.Option

	opts = append(opts, ztmcp.WithProfile(p))

	// 本地连接
	if localClientToken != "" {
		localClient := zerotier.NewClient(
			zerotier.WithClientBaseURL("http://localhost:9993"),
			zerotier.WithClientToken(localClientToken),
		)
		opts = append(opts, ztmcp.WithLocalClient(localClient))
	}

	if token != "" {
		opts = append(opts, ztmcp.WithCentralToken(token))
	}

	// Central V2 连接
	if v2Token := os.Getenv("ZT_CENTRAL_V2_TOKEN"); v2Token != "" {
		opts = append(opts, ztmcp.WithCentralV2Token(v2Token))
	}

	// profile 选了但对应 token 缺失时，该组工具不会注册。这里说明原因，
	// 否则 MCP 客户端里那个 server 会显示 0 个工具，看起来像坏了。
	switch p {
	case ztmcp.ProfileCentral:
		if token == "" {
			log.Printf("profile=central 但未设置 ZT_CENTRAL_TOKEN，该组工具不会注册")
		}
	case ztmcp.ProfileCentralV2:
		if os.Getenv("ZT_CENTRAL_V2_TOKEN") == "" {
			log.Printf("profile=central-v2 但未设置 ZT_CENTRAL_V2_TOKEN，该组工具不会注册")
		}
	case ztmcp.ProfileLocal:
		if localClientToken == "" {
			log.Printf("profile=local 但未设置 ZT_LOCAL_TOKEN，将尝试读取系统默认 authtoken")
		}
	}

	s := ztmcp.New("zerotier", "1.1.0", opts...)

	if err := s.ServeStdio(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
