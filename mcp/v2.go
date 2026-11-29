package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	centralv2 "github.com/fromsko/zerotier-sdk/central/v2"
	"github.com/mark3labs/mcp-go/mcp"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// v2Response 响应基础接口（所有生成的 V2 Response 均实现该接口）
type v2Response interface {
	StatusCode() int
	Status() string
	GetBody() []byte
}

// hasArg 判断请求参数中是否包含指定 key
func hasArg(req mcp.CallToolRequest, key string) bool {
	_, ok := req.GetArguments()[key]
	return ok
}

// v2Result 统一处理 Central V2 响应：2xx 返回 JSON body，否则返回错误
func v2Result(resp v2Response) (*mcp.CallToolResult, error) {
	statusCode := resp.StatusCode()
	if statusCode < 200 || statusCode >= 300 {
		return errorResult("HTTP %d: %s", statusCode, string(resp.GetBody())), nil
	}

	var out bytes.Buffer
	if err := json.Indent(&out, resp.GetBody(), "", "  "); err == nil {
		return mcp.NewToolResultText(out.String()), nil
	}
	return mcp.NewToolResultText(string(resp.GetBody())), nil
}

var (
	errActionRequired = errors.New("缺少必需参数 action")
	errUnknownAction  = "未知的 action：%s"
	errRolesEmpty     = errors.New("roles 不能为空")
	errEmailsEmpty    = errors.New("emails 不能为空")
	errNoAllowedSvcs  = errors.New("allowed_services 解析后为空")
	errScopeRequired  = errors.New("scope 只能是 org / network / network_group")
)

// registerCentralV2Tools 注册 Central V2 工具。
//
// 工具定义每次请求都会重新注入上下文，65 个细粒度工具约 7k token。
// 这里按「一个资源一个工具 + action 参数」收敛为 13 个意图工具，
// 覆盖同样的 65 个端点。
func (s *Server) registerCentralV2Tools() {
	// ============================================
	// 组织
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_orgs",
			mcp.WithDescription("管理 Central V2 组织。action: list 列出 / get 详情 / create 创建 / update 改名 / delete 删除 / subscription 订阅配额 / network_groups 列出网络组 / invite_users 邀请成员"),
			mcp.WithString("action", mcp.Required(), mcp.Description("list | get | create | update | delete | subscription | network_groups | invite_users")),
			mcp.WithString("org_id", mcp.Description("组织 ID（get/update/delete/subscription/network_groups/invite_users 必填）")),
			mcp.WithString("name", mcp.Description("组织名称（create/update 必填）")),
			mcp.WithString("emails", mcp.Description("被邀请人邮箱，多个用逗号分隔（invite_users 必填）")),
			mcp.WithBoolean("stats", mcp.Description("network_groups 时包含统计信息")),
		),
		s.handleV2OrgsTool,
	)

	// ============================================
	// 网络组
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_network_groups",
			mcp.WithDescription("管理 Central V2 网络组。action: list 列出 / get 详情 / create 创建 / update 更新 / delete 删除 / networks 列出组内网络"),
			mcp.WithString("action", mcp.Required(), mcp.Description("list | get | create | update | delete | networks")),
			mcp.WithString("org_id", mcp.Description("组织 ID（list 可按此过滤，create 必填）")),
			mcp.WithString("network_group_id", mcp.Description("网络组 ID（get/update/delete/networks 必填）")),
			mcp.WithString("name", mcp.Description("网络组名称（create 必填，update 可选）")),
			mcp.WithString("description", mcp.Description("网络组描述")),
			mcp.WithBoolean("stats", mcp.Description("list/networks 时包含统计信息")),
		),
		s.handleV2NetworkGroupsTool,
	)

	// ============================================
	// 网络
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_networks",
			mcp.WithDescription("管理 Central V2 网络。action: list 列出 / get 详情 / create 创建 / update 更新 / delete 删除"),
			mcp.WithString("action", mcp.Required(), mcp.Description("list | get | create | update | delete")),
			mcp.WithString("network_group_id", mcp.Description("网络组 ID（create 必填）")),
			mcp.WithString("network_id", mcp.Description("网络 ID（get/update/delete 必填）")),
			mcp.WithString("org_id", mcp.Description("组织 ID（list 可按此过滤）")),
			mcp.WithString("name", mcp.Description("网络名称（create 必填，update 可选）")),
			mcp.WithString("description", mcp.Description("网络描述")),
			mcp.WithString("v4_subnet", mcp.Description("IPv4 子网 CIDR，例如 192.168.192.0/24")),
			mcp.WithString("v6_subnet", mcp.Description("IPv6 子网 CIDR")),
			mcp.WithString("start_ip", mcp.Description("IPv4 分配池起始地址")),
			mcp.WithString("end_ip", mcp.Description("IPv4 分配池结束地址")),
			mcp.WithBoolean("private", mcp.Description("是否为私有网络")),
			mcp.WithBoolean("enable_broadcast", mcp.Description("是否启用广播")),
			mcp.WithNumber("mtu", mcp.Description("MTU")),
			mcp.WithNumber("multicast_limit", mcp.Description("组播限制")),
			mcp.WithBoolean("stats", mcp.Description("list 时包含统计信息")),
		),
		s.handleV2NetworksTool,
	)

	// ============================================
	// 成员查询与维护
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_members",
			mcp.WithDescription("查询与维护 Central V2 网络成员。action: list 列出 / get 详情 / update 更新属性 / add 批量加入设备 / remove 批量移除设备"),
			mcp.WithString("action", mcp.Required(), mcp.Description("list | get | update | add | remove")),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_id", mcp.Description("成员/设备 ID（get/update 必填）")),
			mcp.WithString("device_ids", mcp.Description("设备 ID（10 位十六进制），多个用逗号分隔（add/remove 必填）")),
			mcp.WithString("names", mcp.Description("设备名称，与 device_ids 一一对应（仅 add 用）")),
			mcp.WithString("name", mcp.Description("成员显示名（仅 update 用）")),
			mcp.WithString("description", mcp.Description("设备描述")),
			mcp.WithString("ipv4_assignments", mcp.Description("静态 IPv4 地址，多个用逗号分隔")),
			mcp.WithString("ipv6_assignments", mcp.Description("静态 IPv6 地址，多个用逗号分隔")),
			mcp.WithBoolean("active_bridge", mcp.Description("设备是否作为主动网桥")),
			mcp.WithBoolean("no_auto_assign_ips", mcp.Description("是否关闭自动分配 IP")),
		),
		s.handleV2MembersTool,
	)

	// ============================================
	// 成员授权动作
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_member_action",
			mcp.WithDescription("对 Central V2 网络成员执行授权动作。action: authorize 授权 / deauthorize 取消授权 / reject 拒绝加入申请。传 member_id 处理单个，传 member_ids 批量处理"),
			mcp.WithString("action", mcp.Required(), mcp.Description("authorize | deauthorize | reject")),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_id", mcp.Description("单个成员/设备 ID")),
			mcp.WithString("member_ids", mcp.Description("多个成员/设备 ID，用逗号分隔")),
		),
		s.handleV2MemberActionTool,
	)

	// ============================================
	// Webhooks
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_webhooks",
			mcp.WithDescription("管理 Central V2 组织的 Webhook。action: list 列出 / get 详情 / create 创建 / update 更新 / delete 删除 / rotate_secret 轮换签名密钥 / delete_secret 提前作废旧密钥"),
			mcp.WithString("action", mcp.Required(), mcp.Description("list | get | create | update | delete | rotate_secret | delete_secret")),
			mcp.WithString("org_id", mcp.Description("组织 ID（list/create 必填）")),
			mcp.WithString("webhook_id", mcp.Description("Webhook ID（除 list/create 外必填）")),
			mcp.WithString("url", mcp.Description("接收事件的 HTTPS URL，必须是域名不能是 IP 或内网地址（create 必填）")),
			mcp.WithString("events", mcp.Description("事件类型，多个用逗号分隔（create 必填）")),
			mcp.WithString("description", mcp.Description("Webhook 描述")),
			mcp.WithNumber("overlap_hours", mcp.Description("rotate_secret 时旧密钥继续有效的小时数，默认 24，0 表示立即失效")),
		),
		s.handleV2WebhooksTool,
	)

	// ============================================
	// Service Accounts
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_service_accounts",
			mcp.WithDescription("管理 Central V2 服务账号（自动化凭据，不占用户席位）。action: list 列出 / get 详情 / create 创建 / update 更新 / delete 删除"),
			mcp.WithString("action", mcp.Required(), mcp.Description("list | get | create | update | delete")),
			mcp.WithString("org_id", mcp.Description("组织 ID（list/create 必填）")),
			mcp.WithString("service_account_id", mcp.Description("服务账号 ID（get/update/delete 必填）")),
			mcp.WithString("id", mcp.Description("服务账号标识，组织内唯一（create 必填）")),
			mcp.WithString("name", mcp.Description("服务账号名称（create 必填，update 可选）")),
			mcp.WithString("description", mcp.Description("服务账号描述")),
		),
		s.handleV2ServiceAccountsTool,
	)

	// ============================================
	// API Keys
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_api_keys",
			mcp.WithDescription("管理服务账号下的 API Key。action: get 详情 / create 创建 / update 改描述 / delete 删除。create 返回的 secret 只出现一次，需妥善保存"),
			mcp.WithString("action", mcp.Required(), mcp.Description("get | create | update | delete")),
			mcp.WithString("service_account_id", mcp.Description("服务账号 ID（create 必填）")),
			mcp.WithString("api_key_id", mcp.Description("API Key ID（get/update/delete 必填）")),
			mcp.WithString("expires", mcp.Description("过期时间，RFC3339 格式，例如 2027-01-01T00:00:00Z（create 必填）")),
			mcp.WithString("description", mcp.Description("API Key 描述")),
		),
		s.handleV2ApiKeysTool,
	)

	// ============================================
	// IAM / ReBAC
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_iam",
			mcp.WithDescription("管理 Central V2 的 IAM/ReBAC 权限。组织角色（Owner/Admin/Editor/Viewer）向下继承到网络组和网络；资源级角色只在指定层级及以下生效。action: get 查分配 / add 授予 / remove 撤销 / replace 全量替换 / tree 权限树 / search_principals 按邮箱搜主体"),
			mcp.WithString("action", mcp.Required(), mcp.Description("get | add | remove | replace | tree | search_principals")),
			mcp.WithString("scope", mcp.Required(), mcp.Description("org | network | network_group")),
			mcp.WithString("org_id", mcp.Description("组织 ID（scope=org 必填，search_principals 必填）")),
			mcp.WithString("network_id", mcp.Description("网络 ID（scope=network 必填）")),
			mcp.WithString("network_group_id", mcp.Description("网络组 ID（scope=network_group 必填）")),
			mcp.WithString("principal", mcp.Description("主体，用户或服务账号的邮箱（add/remove/replace 必填）")),
			mcp.WithString("roles", mcp.Description("角色，多个用逗号分隔，如 Owner,Admin,Editor,Viewer 或 NetworkAdmin,NetworkEditor（add/remove/replace 必填）")),
			mcp.WithString("search", mcp.Description("搜索词，匹配邮箱地址（search_principals 必填）")),
		),
		s.handleV2IamTool,
	)

	// ============================================
	// 权限检查
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_permissions",
			mcp.WithDescription("检查当前 API key 对指定资源是否拥有某权限"),
			mcp.WithString("permission", mcp.Required(), mcp.Description("权限名，如 network:read、network:authorize")),
			mcp.WithString("resource_type", mcp.Required(), mcp.Description("资源类型：org / network / network_group")),
			mcp.WithString("resource_id", mcp.Required(), mcp.Description("资源 ID")),
		),
		s.handleV2PermissionsTool,
	)

	// ============================================
	// Flow Rules
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_flow_rules",
			mcp.WithDescription("管理 Central V2 网络的流规则。action: get 获取 / update 更新。kind=custom 写 ZeroTier 规则源码（需 Scale/Enterprise 计划），kind=isolation 做端口过滤"),
			mcp.WithString("action", mcp.Required(), mcp.Description("get | update")),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("kind", mcp.Description("规则类型：custom / isolation（update 必填）")),
			mcp.WithString("source", mcp.Description("kind=custom 时的 ZeroTier 规则源码")),
			mcp.WithBoolean("enable_service_filter", mcp.Description("kind=isolation：是否只放行 allowed_services")),
			mcp.WithBoolean("block_non_ip", mcp.Description("kind=isolation：是否拦截非 IP 流量")),
			mcp.WithString("allowed_services", mcp.Description("kind=isolation：放行的端口列表，如 80/tcp,443/tcp")),
			mcp.WithString("excluded_device_ids", mcp.Description("kind=isolation：豁免隔离的设备 ID，多个用逗号分隔")),
		),
		s.handleV2FlowRulesTool,
	)

	// ============================================
	// 当前用户
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_v2_user",
			mcp.WithDescription("管理当前用户（API key 持有者自身）。action: update 改姓名 / delete 删除账号（不可恢复，会移除其在所有组织的成员身份）"),
			mcp.WithString("action", mcp.Required(), mcp.Description("update | delete")),
			mcp.WithString("first_name", mcp.Description("名字")),
			mcp.WithString("last_name", mcp.Description("姓氏")),
		),
		s.handleV2UserTool,
	)
}

// ============================================
// 组织
// ============================================

// handleV2OrgsTool 组织管理
func (s *Server) handleV2OrgsTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "list":
		resp, err := s.centralV2Client.ListOrgsWithResponse(ctx, nil)
		if err != nil {
			return errorResult("列出组织失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "delete", "subscription", "network_groups", "invite_users", "update":
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=%s 需要 org_id", action), nil
		}

		switch action {
		case "get":
			resp, err := s.centralV2Client.GetOrgWithResponse(ctx, orgID)
			if err != nil {
				return errorResult("获取组织失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete":
			resp, err := s.centralV2Client.DeleteOrgWithResponse(ctx, orgID)
			if err != nil {
				return errorResult("删除组织失败: %v", err), nil
			}
			return v2Result(resp)

		case "subscription":
			resp, err := s.centralV2Client.GetOrgSubscriptionWithResponse(ctx, orgID)
			if err != nil {
				return errorResult("获取组织订阅失败: %v", err), nil
			}
			return v2Result(resp)

		case "network_groups":
			params := &centralv2.ListOrgNetworkGroupsParams{}
			if v := parseBool(req, "stats"); v != nil {
				params.Stats = v
			}
			resp, err := s.centralV2Client.ListOrgNetworkGroupsWithResponse(ctx, orgID, params)
			if err != nil {
				return errorResult("列出网络组失败: %v", err), nil
			}
			return v2Result(resp)

		case "invite_users":
			emails := splitOrEmpty(req.GetString("emails", ""))
			if len(emails) == 0 {
				return errorResult("%s", errEmailsEmpty), nil
			}
			typed := make([]openapi_types.Email, 0, len(emails))
			for _, e := range emails {
				typed = append(typed, openapi_types.Email(e))
			}
			resp, err := s.centralV2Client.InviteUsersWithResponse(ctx, orgID, centralv2.Invite{Emails: typed})
			if err != nil {
				return errorResult("邀请用户失败: %v", err), nil
			}
			return v2Result(resp)

		case "update":
			name, err := req.RequireString("name")
			if err != nil {
				return errorResult("action=update 需要 name"), nil
			}
			resp, err := s.centralV2Client.UpdateOrgWithResponse(ctx, orgID, centralv2.UpdateOrgRequest{Name: &name})
			if err != nil {
				return errorResult("更新组织失败: %v", err), nil
			}
			return v2Result(resp)
		}

	case "create":
		name, err := req.RequireString("name")
		if err != nil {
			return errorResult("action=create 需要 name"), nil
		}
		resp, err := s.centralV2Client.CreateOrgWithResponse(ctx, centralv2.CreateOrgRequest{Name: name})
		if err != nil {
			return errorResult("创建组织失败: %v", err), nil
		}
		return v2Result(resp)

	default:
		return errorResult(errUnknownAction, action), nil
	}

	// 上面的分支均已 return，这里只是满足 Go 的流程分析
	return errorResult(errUnknownAction, action), nil
}

// ============================================
// 网络组
// ============================================

// handleV2NetworkGroupsTool 网络组管理
func (s *Server) handleV2NetworkGroupsTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "list":
		params := &centralv2.ListNetworkGroupsParams{}
		if orgID := req.GetString("org_id", ""); orgID != "" {
			params.OrgId = &orgID
		}
		if v := parseBool(req, "stats"); v != nil {
			params.Stats = v
		}
		resp, err := s.centralV2Client.ListNetworkGroupsWithResponse(ctx, params)
		if err != nil {
			return errorResult("列出网络组失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "delete", "networks", "update":
		id, err := req.RequireString("network_group_id")
		if err != nil {
			return errorResult("action=%s 需要 network_group_id", action), nil
		}

		switch action {
		case "get":
			resp, err := s.centralV2Client.GetNetworkGroupWithResponse(ctx, id)
			if err != nil {
				return errorResult("获取网络组失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete":
			resp, err := s.centralV2Client.DeleteNetworkGroupWithResponse(ctx, id)
			if err != nil {
				return errorResult("删除网络组失败: %v", err), nil
			}
			return v2Result(resp)

		case "networks":
			params := &centralv2.ListNetworkGroupNetworksParams{}
			if v := parseBool(req, "stats"); v != nil {
				params.Stats = v
			}
			resp, err := s.centralV2Client.ListNetworkGroupNetworksWithResponse(ctx, id, params)
			if err != nil {
				return errorResult("列出组内网络失败: %v", err), nil
			}
			return v2Result(resp)

		case "update":
			body := centralv2.UpdateNetworkGroupRequest{}
			if name := req.GetString("name", ""); name != "" {
				body.Name = &name
			}
			if desc := req.GetString("description", ""); desc != "" {
				body.Description = &desc
			}
			resp, err := s.centralV2Client.UpdateNetworkGroupWithResponse(ctx, id, body)
			if err != nil {
				return errorResult("更新网络组失败: %v", err), nil
			}
			return v2Result(resp)
		}

	case "create":
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=create 需要 org_id"), nil
		}
		name, err := req.RequireString("name")
		if err != nil {
			return errorResult("action=create 需要 name"), nil
		}
		body := centralv2.CreateNetworkGroupRequest{Name: name}
		if desc := req.GetString("description", ""); desc != "" {
			body.Description = &desc
		}
		resp, err := s.centralV2Client.CreateNetworkGroupWithResponse(ctx, orgID, body)
		if err != nil {
			return errorResult("创建网络组失败: %v", err), nil
		}
		return v2Result(resp)

	default:
		return errorResult(errUnknownAction, action), nil
	}

	// 上面的分支均已 return，这里只是满足 Go 的流程分析
	return errorResult(errUnknownAction, action), nil
}

// ============================================
// 网络
// ============================================

// v2NetworkConfig 从请求参数构造网络配置，未提供的字段留空
func v2NetworkConfig(req mcp.CallToolRequest) *centralv2.NetworkConfigRequest {
	cfg := &centralv2.NetworkConfigRequest{}
	if v := req.GetString("v4_subnet", ""); v != "" {
		cfg.V4Subnet = &v
	}
	if v := req.GetString("v6_subnet", ""); v != "" {
		cfg.V6Subnet = &v
	}
	if startIP := req.GetString("start_ip", ""); startIP != "" {
		if endIP := req.GetString("end_ip", ""); endIP != "" {
			cfg.V4IpAssignmentPools = &[]centralv2.IPRange{
				{IpRangeStart: startIP, IpRangeEnd: endIP},
			}
			cfg.V4AssignmentMode = &centralv2.IPV4AssignMode{Zt: true}
		}
	}
	if v := parseBool(req, "private"); v != nil {
		cfg.Private = v
	}
	if v := parseBool(req, "enable_broadcast"); v != nil {
		cfg.EnableBroadcast = v
	}
	if hasArg(req, "mtu") {
		mtu := req.GetInt("mtu", 2800)
		cfg.Mtu = &mtu
	}
	if hasArg(req, "multicast_limit") {
		limit := req.GetInt("multicast_limit", 32)
		cfg.MulticastLimit = &limit
	}
	return cfg
}

// handleV2NetworksTool 网络管理
func (s *Server) handleV2NetworksTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "list":
		params := &centralv2.ListNetworksParams{}
		if orgID := req.GetString("org_id", ""); orgID != "" {
			params.OrgId = &orgID
		}
		if req.GetBool("stats", false) {
			stats := true
			params.Stats = &stats
		}
		resp, err := s.centralV2Client.ListNetworksWithResponse(ctx, params)
		if err != nil {
			return errorResult("列出网络失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "delete", "update":
		id, err := req.RequireString("network_id")
		if err != nil {
			return errorResult("action=%s 需要 network_id", action), nil
		}

		switch action {
		case "get":
			resp, err := s.centralV2Client.GetNetworkWithResponse(ctx, id)
			if err != nil {
				return errorResult("获取网络失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete":
			resp, err := s.centralV2Client.DeleteNetworkWithResponse(ctx, id)
			if err != nil {
				return errorResult("删除网络失败: %v", err), nil
			}
			return v2Result(resp)

		case "update":
			body := centralv2.UpdateNetworkRequest{}
			if name := req.GetString("name", ""); name != "" {
				body.Name = &name
			}
			if desc := req.GetString("description", ""); desc != "" {
				body.Description = &desc
			}
			cfg := v2NetworkConfig(req)
			if cfg.V4Subnet != nil || cfg.V6Subnet != nil || cfg.V4IpAssignmentPools != nil ||
				cfg.Private != nil || cfg.EnableBroadcast != nil || cfg.Mtu != nil || cfg.MulticastLimit != nil {
				body.Config = cfg
			}
			resp, err := s.centralV2Client.UpdateNetworkWithResponse(ctx, id, body)
			if err != nil {
				return errorResult("更新网络失败: %v", err), nil
			}
			return v2Result(resp)
		}

	case "create":
		groupID, err := req.RequireString("network_group_id")
		if err != nil {
			return errorResult("action=create 需要 network_group_id"), nil
		}
		name, err := req.RequireString("name")
		if err != nil {
			return errorResult("action=create 需要 name"), nil
		}
		body := centralv2.CreateNetworkRequest{Name: name}
		if desc := req.GetString("description", ""); desc != "" {
			body.Description = &desc
		}
		cfg := v2NetworkConfig(req)
		if cfg.V4Subnet != nil || cfg.V4IpAssignmentPools != nil || cfg.Private != nil ||
			cfg.EnableBroadcast != nil || cfg.Mtu != nil || cfg.MulticastLimit != nil {
			body.Config = cfg
		}
		resp, err := s.centralV2Client.CreateNetworkWithResponse(ctx, groupID, body)
		if err != nil {
			return errorResult("创建网络失败: %v", err), nil
		}
		return v2Result(resp)

	default:
		return errorResult(errUnknownAction, action), nil
	}

	// 上面的分支均已 return，这里只是满足 Go 的流程分析
	return errorResult(errUnknownAction, action), nil
}

// ============================================
// 成员
// ============================================

// handleV2MembersTool 成员查询与维护
func (s *Server) handleV2MembersTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	switch action {
	case "list":
		resp, err := s.centralV2Client.ListNetworkMembersWithResponse(ctx, networkID)
		if err != nil {
			return errorResult("列出成员失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "update":
		memberID, err := req.RequireString("member_id")
		if err != nil {
			return errorResult("action=%s 需要 member_id", action), nil
		}

		if action == "get" {
			resp, err := s.centralV2Client.GetNetworkMemberWithResponse(ctx, networkID, memberID)
			if err != nil {
				return errorResult("获取成员失败: %v", err), nil
			}
			return v2Result(resp)
		}

		body := centralv2.UpdateMemberRequest{}
		// update 用单数 name；为兼容仍接受 names（取第一项）
		name := req.GetString("name", "")
		if name == "" {
			if names := splitOrEmpty(req.GetString("names", "")); len(names) > 0 {
				name = names[0]
			}
		}
		if name != "" {
			body.Name = &name
		}
		if desc := req.GetString("description", ""); desc != "" {
			body.Description = &desc
		}
		if v4s := splitOrEmpty(req.GetString("ipv4_assignments", "")); len(v4s) > 0 {
			body.Ipv4Assignments = &v4s
		}
		if v6s := splitOrEmpty(req.GetString("ipv6_assignments", "")); len(v6s) > 0 {
			body.Ipv6Assignments = &v6s
		}
		if v := parseBool(req, "active_bridge"); v != nil {
			body.ActiveBridge = v
		}
		if v := parseBool(req, "no_auto_assign_ips"); v != nil {
			body.NoAutoAssignIps = v
		}
		resp, err := s.centralV2Client.UpdateNetworkMemberWithResponse(ctx, networkID, memberID, body)
		if err != nil {
			return errorResult("更新成员失败: %v", err), nil
		}
		return v2Result(resp)

	case "add", "remove":
		ids := parseIPList(req.GetString("device_ids", ""))
		if len(ids) == 0 {
			return errorResult("action=%s 需要 device_ids", action), nil
		}

		if action == "remove" {
			body := make(centralv2.RemoveNetworkMembersJSONBody, 0, len(ids))
			for _, id := range ids {
				body = append(body, centralv2.DeleteMembersRequest{DeviceId: id})
			}
			resp, err := s.centralV2Client.RemoveNetworkMembersWithResponse(ctx, networkID, body)
			if err != nil {
				return errorResult("移除设备失败: %v", err), nil
			}
			return v2Result(resp)
		}

		names := splitOrEmpty(req.GetString("names", ""))
		v4s := splitOrEmpty(req.GetString("ipv4_assignments", ""))
		v6s := splitOrEmpty(req.GetString("ipv6_assignments", ""))
		activeBridge := parseBool(req, "active_bridge")

		body := make(centralv2.AddNetworkMembersJSONBody, 0, len(ids))
		for i, id := range ids {
			member := centralv2.PostMembersRequest{DeviceId: id}
			if i < len(names) {
				member.Name = &names[i]
			}
			if i < len(v4s) {
				member.Ipv4Assignments = &[]string{v4s[i]}
			}
			if i < len(v6s) {
				member.Ipv6Assignments = &[]string{v6s[i]}
			}
			if activeBridge != nil {
				member.ActiveBridge = activeBridge
			}
			body = append(body, member)
		}
		resp, err := s.centralV2Client.AddNetworkMembersWithResponse(ctx, networkID, body)
		if err != nil {
			return errorResult("加入设备失败: %v", err), nil
		}
		return v2Result(resp)

	default:
		return errorResult(errUnknownAction, action), nil
	}
}

// handleV2MemberActionTool 成员授权动作（单个或批量）
func (s *Server) handleV2MemberActionTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	switch action {
	case "authorize", "deauthorize", "reject":
	default:
		return errorResult(errUnknownAction, action), nil
	}

	single := req.GetString("member_id", "")
	batch := parseIPList(req.GetString("member_ids", ""))
	if single == "" && len(batch) == 0 {
		return errorResult("需要 member_id 或 member_ids 之一"), nil
	}

	// 单个成员走单端点，多个走批量端点
	if single != "" {
		var resp v2Response
		switch action {
		case "authorize":
			resp, err = s.centralV2Client.AuthorizeNetworkMemberWithResponse(ctx, networkID, single)
		case "deauthorize":
			resp, err = s.centralV2Client.DeauthorizeNetworkMemberWithResponse(ctx, networkID, single)
		case "reject":
			resp, err = s.centralV2Client.RejectNetworkMemberWithResponse(ctx, networkID, single)
		}
		if err != nil {
			return errorResult("%s 成员失败: %v", action, err), nil
		}
		return v2Result(resp)
	}

	var resp v2Response
	switch action {
	case "authorize":
		resp, err = s.centralV2Client.AuthorizeNetworkMembersWithResponse(ctx, networkID, batch)
	case "deauthorize":
		resp, err = s.centralV2Client.DeauthorizeNetworkMembersWithResponse(ctx, networkID, batch)
	case "reject":
		resp, err = s.centralV2Client.RejectNetworkMembersWithResponse(ctx, networkID, batch)
	}
	if err != nil {
		return errorResult("批量%s失败: %v", action, err), nil
	}
	return v2Result(resp)
}

// ============================================
// Webhooks
// ============================================

// handleV2WebhooksTool Webhook 管理
func (s *Server) handleV2WebhooksTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "list":
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=list 需要 org_id"), nil
		}
		resp, err := s.centralV2Client.ListWebhooksWithResponse(ctx, orgID)
		if err != nil {
			return errorResult("列出 Webhook 失败: %v", err), nil
		}
		return v2Result(resp)

	case "create":
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=create 需要 org_id"), nil
		}
		url, err := req.RequireString("url")
		if err != nil {
			return errorResult("action=create 需要 url"), nil
		}
		events, err := req.RequireString("events")
		if err != nil {
			return errorResult("action=create 需要 events"), nil
		}
		body := centralv2.CreateWebhookRequest{Url: url, EventList: parseIPList(events)}
		if desc := req.GetString("description", ""); desc != "" {
			body.Description = &desc
		}
		resp, err := s.centralV2Client.CreateWebhookWithResponse(ctx, orgID, body)
		if err != nil {
			return errorResult("创建 Webhook 失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "delete", "rotate_secret", "delete_secret", "update":
		id, err := req.RequireString("webhook_id")
		if err != nil {
			return errorResult("action=%s 需要 webhook_id", action), nil
		}

		switch action {
		case "get":
			resp, err := s.centralV2Client.GetWebhookWithResponse(ctx, id)
			if err != nil {
				return errorResult("获取 Webhook 失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete":
			resp, err := s.centralV2Client.DeleteWebhookWithResponse(ctx, id)
			if err != nil {
				return errorResult("删除 Webhook 失败: %v", err), nil
			}
			return v2Result(resp)

		case "rotate_secret":
			body := centralv2.RotateWebhookSecretRequest{}
			if hasArg(req, "overlap_hours") {
				hours := req.GetInt("overlap_hours", 24)
				body.OverlapHours = &hours
			}
			resp, err := s.centralV2Client.RotateWebhookSecretWithResponse(ctx, id, body)
			if err != nil {
				return errorResult("轮换密钥失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete_secret":
			resp, err := s.centralV2Client.DeleteWebhookSecretWithResponse(ctx, id)
			if err != nil {
				return errorResult("作废旧密钥失败: %v", err), nil
			}
			return v2Result(resp)

		case "update":
			body := centralv2.UpdateWebhookRequest{}
			if url := req.GetString("url", ""); url != "" {
				body.Url = &url
			}
			if events := req.GetString("events", ""); events != "" {
				list := parseIPList(events)
				body.EventList = &list
			}
			if desc := req.GetString("description", ""); desc != "" {
				body.Description = &desc
			}
			resp, err := s.centralV2Client.UpdateWebhookWithResponse(ctx, id, body)
			if err != nil {
				return errorResult("更新 Webhook 失败: %v", err), nil
			}
			return v2Result(resp)
		}

	default:
		return errorResult(errUnknownAction, action), nil
	}

	// 上面的分支均已 return，这里只是满足 Go 的流程分析
	return errorResult(errUnknownAction, action), nil
}

// ============================================
// Service Accounts
// ============================================

// handleV2ServiceAccountsTool 服务账号管理
func (s *Server) handleV2ServiceAccountsTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "list":
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=list 需要 org_id"), nil
		}
		resp, err := s.centralV2Client.ListServiceAccountsWithResponse(ctx, orgID)
		if err != nil {
			return errorResult("列出服务账号失败: %v", err), nil
		}
		return v2Result(resp)

	case "create":
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=create 需要 org_id"), nil
		}
		id, err := req.RequireString("id")
		if err != nil {
			return errorResult("action=create 需要 id"), nil
		}
		name, err := req.RequireString("name")
		if err != nil {
			return errorResult("action=create 需要 name"), nil
		}
		body := centralv2.CreateServiceAccountRequest{Id: id, Name: name}
		if desc := req.GetString("description", ""); desc != "" {
			body.Description = &desc
		}
		resp, err := s.centralV2Client.CreateServiceAccountWithResponse(ctx, orgID, body)
		if err != nil {
			return errorResult("创建服务账号失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "update", "delete":
		id, err := req.RequireString("service_account_id")
		if err != nil {
			return errorResult("action=%s 需要 service_account_id", action), nil
		}

		switch action {
		case "get":
			resp, err := s.centralV2Client.GetServiceAccountWithResponse(ctx, id)
			if err != nil {
				return errorResult("获取服务账号失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete":
			resp, err := s.centralV2Client.DeleteServiceAccountWithResponse(ctx, id)
			if err != nil {
				return errorResult("删除服务账号失败: %v", err), nil
			}
			return v2Result(resp)

		case "update":
			body := centralv2.UpdateServiceAccountRequest{}
			if name := req.GetString("name", ""); name != "" {
				body.Name = &name
			}
			if desc := req.GetString("description", ""); desc != "" {
				body.Description = &desc
			}
			resp, err := s.centralV2Client.UpdateServiceAccountWithResponse(ctx, id, body)
			if err != nil {
				return errorResult("更新服务账号失败: %v", err), nil
			}
			return v2Result(resp)
		}

	default:
		return errorResult(errUnknownAction, action), nil
	}

	// 上面的分支均已 return，这里只是满足 Go 的流程分析
	return errorResult(errUnknownAction, action), nil
}

// ============================================
// API Keys
// ============================================

// handleV2ApiKeysTool API Key 管理
func (s *Server) handleV2ApiKeysTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "create":
		id, err := req.RequireString("service_account_id")
		if err != nil {
			return errorResult("action=create 需要 service_account_id"), nil
		}
		expiresRaw, err := req.RequireString("expires")
		if err != nil {
			return errorResult("action=create 需要 expires"), nil
		}
		expires, err := time.Parse(time.RFC3339, expiresRaw)
		if err != nil {
			return errorResult("expires 需要 RFC3339 格式，例如 2027-01-01T00:00:00Z: %v", err), nil
		}
		body := centralv2.CreateApiKeyRequest{Expires: expires}
		if desc := req.GetString("description", ""); desc != "" {
			body.Description = &desc
		}
		resp, err := s.centralV2Client.CreateApiKeyWithResponse(ctx, id, body)
		if err != nil {
			return errorResult("创建 API Key 失败: %v", err), nil
		}
		return v2Result(resp)

	case "get", "update", "delete":
		id, err := req.RequireString("api_key_id")
		if err != nil {
			return errorResult("action=%s 需要 api_key_id", action), nil
		}

		switch action {
		case "get":
			resp, err := s.centralV2Client.GetApiKeyWithResponse(ctx, id)
			if err != nil {
				return errorResult("获取 API Key 失败: %v", err), nil
			}
			return v2Result(resp)

		case "delete":
			resp, err := s.centralV2Client.DeleteApiKeyWithResponse(ctx, id)
			if err != nil {
				return errorResult("删除 API Key 失败: %v", err), nil
			}
			return v2Result(resp)

		case "update":
			body := centralv2.UpdateApiKeyRequest{}
			if desc := req.GetString("description", ""); desc != "" {
				body.Description = &desc
			}
			resp, err := s.centralV2Client.UpdateApiKeyWithResponse(ctx, id, body)
			if err != nil {
				return errorResult("更新 API Key 失败: %v", err), nil
			}
			return v2Result(resp)
		}

	default:
		return errorResult(errUnknownAction, action), nil
	}

	// 上面的分支均已 return，这里只是满足 Go 的流程分析
	return errorResult(errUnknownAction, action), nil
}

// ============================================
// IAM / ReBAC
// ============================================

// v2IamBody 从请求参数构造 IAM 请求体
func v2IamBody(req mcp.CallToolRequest) (centralv2.IamRequest, error) {
	principal, err := req.RequireString("principal")
	if err != nil {
		return nil, err
	}
	rolesRaw, err := req.RequireString("roles")
	if err != nil {
		return nil, err
	}

	roles := make([]centralv2.IamRole, 0, 3)
	for _, r := range parseIPList(rolesRaw) {
		roles = append(roles, centralv2.IamRole(r))
	}
	if len(roles) == 0 {
		return nil, errRolesEmpty
	}

	return centralv2.IamRequest{
		{Principal: openapi_types.Email(principal), Roles: roles},
	}, nil
}

// v2ScopeID 按 scope 取出对应的资源 ID
func v2ScopeID(req mcp.CallToolRequest) (scope, resourceID string, err error) {
	scope, err = req.RequireString("scope")
	if err != nil {
		return "", "", err
	}

	switch scope {
	case "org":
		resourceID, err = req.RequireString("org_id")
	case "network":
		resourceID, err = req.RequireString("network_id")
	case "network_group":
		resourceID, err = req.RequireString("network_group_id")
	default:
		return "", "", errScopeRequired
	}
	if err != nil {
		return "", "", fmt.Errorf("scope=%s 需要对应的资源 ID", scope)
	}
	return scope, resourceID, nil
}

// handleV2IamTool IAM 管理
func (s *Server) handleV2IamTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	if action == "search_principals" {
		orgID, err := req.RequireString("org_id")
		if err != nil {
			return errorResult("action=search_principals 需要 org_id"), nil
		}
		search, err := req.RequireString("search")
		if err != nil {
			return errorResult("action=search_principals 需要 search"), nil
		}
		resp, err := s.centralV2Client.SearchPrincipalsWithResponse(ctx, orgID,
			&centralv2.SearchPrincipalsParams{Search: search})
		if err != nil {
			return errorResult("搜索主体失败: %v", err), nil
		}
		return v2Result(resp)
	}

	scope, resourceID, err := v2ScopeID(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	switch action {
	case "get":
		var resp v2Response
		switch scope {
		case "org":
			resp, err = s.centralV2Client.GetOrgIamWithResponse(ctx, resourceID)
		case "network":
			resp, err = s.centralV2Client.GetNetworkIamWithResponse(ctx, resourceID)
		case "network_group":
			resp, err = s.centralV2Client.GetNetworkGroupIamWithResponse(ctx, resourceID)
		}
		if err != nil {
			return errorResult("获取 IAM 失败: %v", err), nil
		}
		return v2Result(resp)

	case "tree":
		if scope != "org" {
			return errorResult("action=tree 只支持 scope=org"), nil
		}
		resp, err := s.centralV2Client.GetOrgIamTreeWithResponse(ctx, resourceID)
		if err != nil {
			return errorResult("获取权限树失败: %v", err), nil
		}
		return v2Result(resp)

	case "add", "remove", "replace":
		body, err := v2IamBody(req)
		if err != nil {
			return errorResult("%s", err.Error()), nil
		}

		var resp v2Response
		switch scope {
		case "org":
			switch action {
			case "add":
				resp, err = s.centralV2Client.AddOrgIamWithResponse(ctx, resourceID, body)
			case "remove":
				resp, err = s.centralV2Client.RemoveOrgIamWithResponse(ctx, resourceID, body)
			case "replace":
				resp, err = s.centralV2Client.ReplaceOrgIamWithResponse(ctx, resourceID, body)
			}
		case "network":
			switch action {
			case "add":
				resp, err = s.centralV2Client.AddNetworkIamWithResponse(ctx, resourceID, body)
			case "remove":
				resp, err = s.centralV2Client.RemoveNetworkIamWithResponse(ctx, resourceID, body)
			case "replace":
				resp, err = s.centralV2Client.ReplaceNetworkIamWithResponse(ctx, resourceID, body)
			}
		case "network_group":
			switch action {
			case "add":
				resp, err = s.centralV2Client.AddNetworkGroupIamWithResponse(ctx, resourceID, body)
			case "remove":
				resp, err = s.centralV2Client.RemoveNetworkGroupIamWithResponse(ctx, resourceID, body)
			case "replace":
				resp, err = s.centralV2Client.ReplaceNetworkGroupIamWithResponse(ctx, resourceID, body)
			}
		}
		if err != nil {
			return errorResult("%s IAM 失败: %v", action, err), nil
		}
		return v2Result(resp)

	default:
		return errorResult(errUnknownAction, action), nil
	}
}

// ============================================
// 权限检查
// ============================================

// handleV2PermissionsTool 检查权限
func (s *Server) handleV2PermissionsTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	permission, err := req.RequireString("permission")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	resourceType, err := req.RequireString("resource_type")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	resourceID, err := req.RequireString("resource_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	body := centralv2.CheckPermissionsJSONBody{
		{
			Permission:   permission,
			ResourceType: centralv2.CheckPermissionRequestResourceType(resourceType),
			ResourceId:   resourceID,
		},
	}

	resp, err := s.centralV2Client.CheckPermissionsWithResponse(ctx, body)
	if err != nil {
		return errorResult("检查权限失败: %v", err), nil
	}
	return v2Result(resp)
}

// ============================================
// Flow Rules
// ============================================

// parseAllowedServices 解析 "80/tcp,443/tcp" 形式的端口列表。
// protocol 支持 tcp/udp/icmp，映射为 IP 协议号；ports 保持 ZeroTier 的
// 单端口、范围或逗号分隔写法。
func parseAllowedServices(s string) ([]centralv2.FlowRuleIsolationAllowedPorts, error) {
	items := parseIPList(s)
	if len(items) == 0 {
		return nil, errNoAllowedSvcs
	}

	out := make([]centralv2.FlowRuleIsolationAllowedPorts, 0, len(items))
	for _, item := range items {
		ports, protocol, ok := strings.Cut(item, "/")
		if !ok {
			return nil, fmt.Errorf("allowed_services 项缺少协议，格式应为 端口/协议，如 80/tcp: %s", item)
		}

		var proto int
		switch strings.ToLower(protocol) {
		case "tcp":
			proto = 6
		case "udp":
			proto = 17
		case "icmp":
			proto = 1
		default:
			n, err := strconv.Atoi(protocol)
			if err != nil {
				return nil, fmt.Errorf("无法识别的协议: %s", protocol)
			}
			proto = n
		}

		out = append(out, centralv2.FlowRuleIsolationAllowedPorts{
			Ports:    ports,
			Protocol: proto,
		})
	}
	return out, nil
}

// handleV2FlowRulesTool 流规则管理
func (s *Server) handleV2FlowRulesTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	if action == "get" {
		resp, err := s.centralV2Client.GetNetworkFlowRulesWithResponse(ctx, networkID)
		if err != nil {
			return errorResult("获取流规则失败: %v", err), nil
		}
		return v2Result(resp)
	}
	if action != "update" {
		return errorResult(errUnknownAction, action), nil
	}

	kind, err := req.RequireString("kind")
	if err != nil {
		return errorResult("action=update 需要 kind"), nil
	}

	var body centralv2.UpdateFlowRulesRequest
	switch strings.ToLower(kind) {
	case "custom":
		source, err := req.RequireString("source")
		if err != nil {
			return errorResult("kind=custom 需要 source"), nil
		}
		if err := body.FromUpdateFlowRulesCustomRequest(centralv2.UpdateFlowRulesCustomRequest{
			Kind: centralv2.UpdateFlowRulesCustomRequestKindCustom,
			Config: &centralv2.UpdateFlowRulesCustomConfig{
				Source: &source,
			},
		}); err != nil {
			return errorResult("构造流规则失败: %v", err), nil
		}

	case "isolation":
		cfg := centralv2.UpdateFlowRulesIsolationConfig{}
		if v := parseBool(req, "enable_service_filter"); v != nil {
			cfg.EnableServiceFilter = v
		}
		if v := parseBool(req, "block_non_ip"); v != nil {
			cfg.BlockNonIP = v
		}
		if services := req.GetString("allowed_services", ""); services != "" {
			svcs, err := parseAllowedServices(services)
			if err != nil {
				return errorResult("%s", err.Error()), nil
			}
			cfg.AllowedServices = &svcs
		}
		if excluded := req.GetString("excluded_device_ids", ""); excluded != "" {
			ids := parseIPList(excluded)
			cfg.ExcludedDeviceIds = &ids
		}
		if err := body.FromUpdateFlowRulesIsolationRequest(centralv2.UpdateFlowRulesIsolationRequest{
			Kind:   centralv2.UpdateFlowRulesIsolationRequestKindIsolation,
			Config: &cfg,
		}); err != nil {
			return errorResult("构造流规则失败: %v", err), nil
		}

	default:
		return errorResult("kind 只支持 custom 或 isolation，收到: %s", kind), nil
	}

	resp, err := s.centralV2Client.UpdateNetworkFlowRulesWithResponse(ctx, networkID, body)
	if err != nil {
		return errorResult("更新流规则失败: %v", err), nil
	}
	return v2Result(resp)
}

// ============================================
// 当前用户
// ============================================

// handleV2UserTool 当前用户管理
func (s *Server) handleV2UserTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := s.ensureCentralV2(); r != nil {
		return r, nil
	}

	action, err := req.RequireString("action")
	if err != nil {
		return errorResult("%s", errActionRequired), nil
	}

	switch action {
	case "update":
		body := centralv2.UpdateUserRequest{}
		if firstName := req.GetString("first_name", ""); firstName != "" {
			body.FirstName = &firstName
		}
		if lastName := req.GetString("last_name", ""); lastName != "" {
			body.LastName = &lastName
		}
		resp, err := s.centralV2Client.UpdateUserWithResponse(ctx, body)
		if err != nil {
			return errorResult("更新用户失败: %v", err), nil
		}
		return v2Result(resp)

	case "delete":
		resp, err := s.centralV2Client.DeleteUserWithResponse(ctx)
		if err != nil {
			return errorResult("删除用户失败: %v", err), nil
		}
		return v2Result(resp)

	default:
		return errorResult(errUnknownAction, action), nil
	}
}

// splitOrEmpty 逗号分隔后去除空白项
func splitOrEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return parseIPList(s)
}
