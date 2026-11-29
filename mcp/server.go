// Package mcp 提供 ZeroTier SDK 的 MCP 服务集成
package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/fromsko/zerotier-sdk/central"
	centralv2 "github.com/fromsko/zerotier-sdk/central/v2"
	"github.com/fromsko/zerotier-sdk/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Server ZeroTier MCP 服务
type Server struct {
	mcpServer       *server.MCPServer
	localClient     client.Client
	centralClient   central.Client
	centralV2Client *centralv2.ClientWithResponses
	profile         Profile
}

// Option 服务配置选项
type Option func(*Server)

// WithLocalClient 设置本地客户端
func WithLocalClient(c client.Client) Option {
	return func(s *Server) {
		s.localClient = c
	}
}

// WithCentralClient 设置云端客户端
func WithCentralClient(c central.Client) Option {
	return func(s *Server) {
		s.centralClient = c
	}
}

// WithCentralV2Client 设置 Central V2 客户端
func WithCentralV2Client(c *centralv2.ClientWithResponses) Option {
	return func(s *Server) {
		s.centralV2Client = c
	}
}

// WithCentralV2Token 使用 Token 创建 Central V2 客户端
func WithCentralV2Token(token string) Option {
	return func(s *Server) {
		c, err := centralv2.NewClientWithToken(token)
		if err != nil {
			// 这里不 panic，让后续调用时返回错误
			return
		}
		s.centralV2Client = c
	}
}

// WithCentralToken 使用 Token 创建云端客户端
func WithCentralToken(token string) Option {
	return func(s *Server) {
		s.centralClient = central.New(token)
	}
}

// New 创建 MCP 服务
func New(name, version string, opts ...Option) *Server {
	s := &Server{}

	for _, opt := range opts {
		opt(s)
	}

	// 默认创建本地客户端
	if s.localClient == nil {
		s.localClient = client.New()
	}

	// 默认注册全部工具组
	if s.profile == "" {
		s.profile = ProfileAll
	}

	// 创建 MCP 服务器
	s.mcpServer = server.NewMCPServer(
		name,
		version,
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	// 注册工具
	s.registerTools()

	return s
}

// ServeStdio 启动 stdio 服务
func (s *Server) ServeStdio() error {
	return server.ServeStdio(s.mcpServer)
}

// MCPServer 返回底层 MCP 服务器（用于自定义扩展）
func (s *Server) MCPServer() *server.MCPServer {
	return s.mcpServer
}

// registerTools 按 profile 注册工具组。
//
// 只按 profile 决定注册与否，不看 token：profile 是使用方的显式选择，
// 选了 central 却因为没配 token 而注册 0 个工具，在客户端里看起来像坏了。
// token 缺失改为在调用时报错，见 ensureCentral / ensureCentralV2。
func (s *Server) registerTools() {
	// 本地 API 工具：节点状态、网络、Peer、配置、健康、Moon、本地控制器
	if s.wants(ProfileLocal) {
		s.registerLocalTools()
		s.registerLocalExtraTools()
	}

	// 云端 API 工具（Central v1）
	if s.wants(ProfileCentral) {
		s.registerCentralTools()
		s.registerCentralExtraTools()
		s.registerBatchTools()
	}

	// Central V2 API 工具
	if s.wants(ProfileCentralV2) {
		s.registerCentralV2Tools()
	}
}

// ensureCentral 确认 Central v1 客户端可用，未配置 token 时返回错误结果
func (s *Server) ensureCentral() *mcp.CallToolResult {
	if s.centralClient == nil {
		return errorResult("未配置 ZT_CENTRAL_TOKEN，无法调用 Central v1 API")
	}
	return nil
}

// ensureCentralV2 确认 Central v2 客户端可用，未配置 token 时返回错误结果
func (s *Server) ensureCentralV2() *mcp.CallToolResult {
	if s.centralV2Client == nil {
		return errorResult("未配置 ZT_CENTRAL_V2_TOKEN，无法调用 Central v2 API")
	}
	return nil
}

// registerLocalTools 注册本地 API 工具
func (s *Server) registerLocalTools() {
	// 获取节点状态
	s.mcpServer.AddTool(
		mcp.NewTool("zt_status",
			mcp.WithDescription("获取本地 ZeroTier 节点状态"),
		),
		s.handleStatus,
	)

	// 列出网络
	s.mcpServer.AddTool(
		mcp.NewTool("zt_networks",
			mcp.WithDescription("列出已加入的 ZeroTier 网络"),
		),
		s.handleNetworks,
	)

	// 加入网络
	s.mcpServer.AddTool(
		mcp.NewTool("zt_join",
			mcp.WithDescription("加入 ZeroTier 网络"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID（16位十六进制）"),
			),
		),
		s.handleJoin,
	)

	// 离开网络
	s.mcpServer.AddTool(
		mcp.NewTool("zt_leave",
			mcp.WithDescription("离开 ZeroTier 网络"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID"),
			),
		),
		s.handleLeave,
	)

	// 列出 Peers
	s.mcpServer.AddTool(
		mcp.NewTool("zt_peers",
			mcp.WithDescription("列出所有 ZeroTier Peers"),
		),
		s.handlePeers,
	)
}

// registerCentralTools 注册云端 API 工具
func (s *Server) registerCentralTools() {
	// 列出云端网络
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_networks",
			mcp.WithDescription("列出云端 ZeroTier 网络"),
		),
		s.handleCentralNetworks,
	)

	// 获取网络成员
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_members",
			mcp.WithDescription("列出网络成员"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID"),
			),
		),
		s.handleCentralMembers,
	)

	// 授权成员
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_authorize",
			mcp.WithDescription("授权网络成员"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID"),
			),
			mcp.WithString("member_id",
				mcp.Required(),
				mcp.Description("成员 ID"),
			),
		),
		s.handleCentralAuthorize,
	)

	// 取消授权
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_deauthorize",
			mcp.WithDescription("取消成员授权"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID"),
			),
			mcp.WithString("member_id",
				mcp.Required(),
				mcp.Description("成员 ID"),
			),
		),
		s.handleCentralDeauthorize,
	)

	// 设置成员昵称
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_set_name",
			mcp.WithDescription("设置成员昵称"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID"),
			),
			mcp.WithString("member_id",
				mcp.Required(),
				mcp.Description("成员 ID"),
			),
			mcp.WithString("name",
				mcp.Required(),
				mcp.Description("新昵称"),
			),
		),
		s.handleCentralSetName,
	)

	// 设置成员 IP
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_set_ip",
			mcp.WithDescription("设置成员 IP 地址"),
			mcp.WithString("network_id",
				mcp.Required(),
				mcp.Description("网络 ID"),
			),
			mcp.WithString("member_id",
				mcp.Required(),
				mcp.Description("成员 ID"),
			),
			mcp.WithString("ip",
				mcp.Required(),
				mcp.Description("IP 地址（多个用逗号分隔）"),
			),
		),
		s.handleCentralSetIP,
	)
}

// ============================================
// 本地 API 处理器
// ============================================

func (s *Server) handleStatus(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	status, err := s.localClient.Status()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取状态失败: %v", err)), nil
	}

	result := fmt.Sprintf(`节点状态:
- 地址: %s
- 版本: %s
- 在线: %v
- TCP回退: %v`,
		status.Address,
		status.Version,
		status.Online,
		status.TCPFallbackActive,
	)

	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleNetworks(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networks, err := s.localClient.Networks().List()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取网络失败: %v", err)), nil
	}

	if len(networks) == 0 {
		return mcp.NewToolResultText("暂未加入任何网络"), nil
	}

	result := "已加入的网络:\n"
	for _, n := range networks {
		result += fmt.Sprintf("\n[%s] %s\n", n.ID, n.Name)
		result += fmt.Sprintf("  状态: %s\n", n.Status)
		result += fmt.Sprintf("  IP: %v\n", n.AssignedAddresses)
	}

	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleJoin(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	network, err := s.localClient.Networks().Join(networkID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("加入网络失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("已加入网络: %s (%s)", network.ID, network.Name)), nil
}

func (s *Server) handleLeave(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if err := s.localClient.Networks().Leave(networkID); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("离开网络失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("已离开网络: %s", networkID)), nil
}

func (s *Server) handlePeers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	peers, err := s.localClient.Peers().List()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取 Peers 失败: %v", err)), nil
	}

	if len(peers) == 0 {
		return mcp.NewToolResultText("暂无 Peers"), nil
	}

	result := "Peers:\n"
	for _, p := range peers {
		result += fmt.Sprintf("\n[%s]\n", p.Address)
		result += fmt.Sprintf("  角色: %s\n", p.Role)
		result += fmt.Sprintf("  版本: %s\n", p.Version)
		result += fmt.Sprintf("  延迟: %dms\n", p.Latency)
	}

	return mcp.NewToolResultText(result), nil
}

// ============================================
// 云端 API 处理器
// ============================================

func (s *Server) handleCentralNetworks(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networks, err := s.centralClient.Networks().List()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取网络失败: %v", err)), nil
	}

	if len(networks) == 0 {
		return mcp.NewToolResultText("暂无网络"), nil
	}

	result := "云端网络:\n"
	for _, n := range networks {
		result += fmt.Sprintf("\n[%s] %s\n", n.ID, n.Config.Name)
		result += fmt.Sprintf("  在线: %d / 授权: %d / 总计: %d\n",
			n.OnlineMemberCount, n.AuthorizedMemberCount, n.TotalMemberCount)
	}

	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleCentralMembers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	members, err := s.centralClient.Networks().Members(networkID).List()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取成员失败: %v", err)), nil
	}

	if len(members) == 0 {
		return mcp.NewToolResultText("暂无成员"), nil
	}

	result := fmt.Sprintf("网络 %s 的成员:\n", networkID)
	for _, m := range members {
		status := "❌"
		if m.Config.Authorized {
			status = "✅"
		}
		result += fmt.Sprintf("\n%s [%s] %s\n", status, m.NodeID, m.Name)
		result += fmt.Sprintf("  IP: %v\n", m.Config.IPAssignments)
	}

	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleCentralAuthorize(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	memberID, err := req.RequireString("member_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	member, err := s.centralClient.Networks().Members(networkID).Authorize(memberID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("授权失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("已授权成员: %s (%s)", member.NodeID, member.Name)), nil
}

func (s *Server) handleCentralDeauthorize(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	memberID, err := req.RequireString("member_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	member, err := s.centralClient.Networks().Members(networkID).Deauthorize(memberID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("取消授权失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("已取消授权: %s (%s)", member.NodeID, member.Name)), nil
}

func (s *Server) handleCentralSetName(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	memberID, err := req.RequireString("member_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	member, err := s.centralClient.Networks().Members(networkID).SetName(memberID, name)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("设置昵称失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("已设置昵称: %s -> %s", member.NodeID, member.Name)), nil
}

func (s *Server) handleCentralSetIP(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentral(); r != nil {
		return r, nil
	}

	networkID, err := req.RequireString("network_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	memberID, err := req.RequireString("member_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ipStr, err := req.RequireString("ip")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// 解析 IP 列表（支持逗号分隔）
	ips := strings.Split(ipStr, ",")
	for i := range ips {
		ips[i] = strings.TrimSpace(ips[i])
	}

	member, err := s.centralClient.Networks().Members(networkID).SetIPAssignments(memberID, ips)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("设置 IP 失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("已设置 IP: %s -> %v", member.NodeID, member.Config.IPAssignments)), nil
}
