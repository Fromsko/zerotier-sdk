package mcp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	centralv2 "github.com/fromsko/zerotier-sdk/central/v2"
	"github.com/mark3labs/mcp-go/mcp"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

var (
	errRolesEmpty       = errors.New("roles 不能为空")
	errMemberIDsEmpty   = errors.New("member_ids 不能为空")
	errDeviceIDsEmpty   = errors.New("device_ids 不能为空")
	errEmailsEmpty      = errors.New("emails 不能为空")
	errAllowedSvcsEmpty = errors.New("allowed_services 解析后为空")
)

// registerCentralV2ExtraTools 注册 Central V2 的补充工具，覆盖 SDK 已生成但
// 此前未暴露给 MCP 的端点：Webhooks、Service Accounts、API Keys、IAM/ReBAC、
// Flow Rules、批量成员操作、组织与网络组管理、权限检查。
func (s *Server) registerCentralV2ExtraTools() {
	// ============================================
	// Webhooks（2026-05-06 起提供）
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_webhooks",
			mcp.WithDescription("列出组织的 Webhook"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2Webhooks,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_webhook",
			mcp.WithDescription("获取 Webhook 详情"),
			mcp.WithString("webhook_id", mcp.Required(), mcp.Description("Webhook ID")),
		),
		s.handleV2Webhook,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_create_webhook",
			mcp.WithDescription("创建 Webhook（URL 必须是 HTTPS 且为域名，不能是 IP 或内网地址）"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("url", mcp.Required(), mcp.Description("接收事件的 HTTPS URL")),
			mcp.WithString("events", mcp.Required(), mcp.Description("事件类型，多个用逗号分隔")),
			mcp.WithString("description", mcp.Description("Webhook 描述")),
		),
		s.handleV2CreateWebhook,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_webhook",
			mcp.WithDescription("更新 Webhook"),
			mcp.WithString("webhook_id", mcp.Required(), mcp.Description("Webhook ID")),
			mcp.WithString("url", mcp.Description("新的 HTTPS URL")),
			mcp.WithString("events", mcp.Description("新的事件类型，多个用逗号分隔")),
			mcp.WithString("description", mcp.Description("Webhook 描述")),
		),
		s.handleV2UpdateWebhook,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_rotate_webhook_secret",
			mcp.WithDescription("轮换 Webhook 签名密钥"),
			mcp.WithString("webhook_id", mcp.Required(), mcp.Description("Webhook ID")),
			mcp.WithNumber("overlap_hours", mcp.Description("旧密钥继续有效的小时数，默认 24，0 表示立即失效")),
		),
		s.handleV2RotateWebhookSecret,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_webhook_secret",
			mcp.WithDescription("提前作废轮换后的旧密钥"),
			mcp.WithString("webhook_id", mcp.Required(), mcp.Description("Webhook ID")),
		),
		s.handleV2DeleteWebhookSecret,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_webhook",
			mcp.WithDescription("删除 Webhook"),
			mcp.WithString("webhook_id", mcp.Required(), mcp.Description("Webhook ID")),
		),
		s.handleV2DeleteWebhook,
	)

	// ============================================
	// Service Accounts（2026-04-15 起提供）
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_service_accounts",
			mcp.WithDescription("列出组织的服务账号"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2ServiceAccounts,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_service_account",
			mcp.WithDescription("获取服务账号详情"),
			mcp.WithString("service_account_id", mcp.Required(), mcp.Description("服务账号 ID")),
		),
		s.handleV2ServiceAccount,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_create_service_account",
			mcp.WithDescription("创建服务账号"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("id", mcp.Required(), mcp.Description("服务账号标识（组织内唯一）")),
			mcp.WithString("name", mcp.Required(), mcp.Description("服务账号名称")),
			mcp.WithString("description", mcp.Description("服务账号描述")),
		),
		s.handleV2CreateServiceAccount,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_service_account",
			mcp.WithDescription("更新服务账号"),
			mcp.WithString("service_account_id", mcp.Required(), mcp.Description("服务账号 ID")),
			mcp.WithString("name", mcp.Description("服务账号名称")),
			mcp.WithString("description", mcp.Description("服务账号描述")),
		),
		s.handleV2UpdateServiceAccount,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_service_account",
			mcp.WithDescription("删除服务账号"),
			mcp.WithString("service_account_id", mcp.Required(), mcp.Description("服务账号 ID")),
		),
		s.handleV2DeleteServiceAccount,
	)

	// ============================================
	// API Keys（挂在服务账号下）
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_api_key",
			mcp.WithDescription("获取 API Key 详情"),
			mcp.WithString("api_key_id", mcp.Required(), mcp.Description("API Key ID")),
		),
		s.handleV2ApiKey,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_create_api_key",
			mcp.WithDescription("为服务账号创建 API Key"),
			mcp.WithString("service_account_id", mcp.Required(), mcp.Description("服务账号 ID")),
			mcp.WithString("expires", mcp.Required(), mcp.Description("过期时间，RFC3339 格式，例如 2027-01-01T00:00:00Z")),
			mcp.WithString("description", mcp.Description("API Key 描述")),
		),
		s.handleV2CreateApiKey,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_api_key",
			mcp.WithDescription("更新 API Key 描述"),
			mcp.WithString("api_key_id", mcp.Required(), mcp.Description("API Key ID")),
			mcp.WithString("description", mcp.Description("API Key 描述")),
		),
		s.handleV2UpdateApiKey,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_api_key",
			mcp.WithDescription("删除 API Key"),
			mcp.WithString("api_key_id", mcp.Required(), mcp.Description("API Key ID")),
		),
		s.handleV2DeleteApiKey,
	)

	// ============================================
	// IAM / ReBAC（组织、网络组、网络三层）
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_org_iam",
			mcp.WithDescription("获取组织的 IAM 角色分配"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2OrgIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_org_iam_tree",
			mcp.WithDescription("获取组织的 IAM 权限树（组织 → 网络组 → 网络）"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2OrgIamTree,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_add_org_iam",
			mcp.WithDescription("给主体授予组织角色（组织角色会向下继承到网络组和网络）"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体，用户或服务账号的邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("角色，多个用逗号分隔，如 Owner,Admin,Editor,Viewer")),
		),
		s.handleV2AddOrgIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_remove_org_iam",
			mcp.WithDescription("撤销主体的组织角色"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("要撤销的角色，多个用逗号分隔")),
		),
		s.handleV2RemoveOrgIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_replace_org_iam",
			mcp.WithDescription("替换主体的全部组织角色（未列出的角色会被移除）"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("替换后的角色，多个用逗号分隔")),
		),
		s.handleV2ReplaceOrgIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_network_iam",
			mcp.WithDescription("获取网络的 IAM 角色分配"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
		),
		s.handleV2NetworkIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_add_network_iam",
			mcp.WithDescription("给主体授予网络角色（仅在该网络生效）"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("角色，多个用逗号分隔，如 NetworkAdmin,NetworkEditor,NetworkViewer")),
		),
		s.handleV2AddNetworkIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_remove_network_iam",
			mcp.WithDescription("撤销主体的网络角色"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("要撤销的角色，多个用逗号分隔")),
		),
		s.handleV2RemoveNetworkIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_replace_network_iam",
			mcp.WithDescription("替换主体的全部网络角色"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("替换后的角色，多个用逗号分隔")),
		),
		s.handleV2ReplaceNetworkIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_network_group_iam",
			mcp.WithDescription("获取网络组的 IAM 角色分配"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
		),
		s.handleV2NetworkGroupIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_add_network_group_iam",
			mcp.WithDescription("给主体授予网络组角色（向下继承到组内网络）"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("角色，多个用逗号分隔，如 NetworkGroupAdmin,NetworkGroupEditor,NetworkGroupViewer")),
		),
		s.handleV2AddNetworkGroupIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_remove_network_group_iam",
			mcp.WithDescription("撤销主体的网络组角色"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("要撤销的角色，多个用逗号分隔")),
		),
		s.handleV2RemoveNetworkGroupIam,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_replace_network_group_iam",
			mcp.WithDescription("替换主体的全部网络组角色"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
			mcp.WithString("principal", mcp.Required(), mcp.Description("主体邮箱")),
			mcp.WithString("roles", mcp.Required(), mcp.Description("替换后的角色，多个用逗号分隔")),
		),
		s.handleV2ReplaceNetworkGroupIam,
	)

	// ============================================
	// 主体搜索与权限检查
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_search_principals",
			mcp.WithDescription("按邮箱搜索组织内的主体（用户、服务账号）"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("search", mcp.Required(), mcp.Description("搜索词，匹配邮箱地址")),
		),
		s.handleV2SearchPrincipals,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_check_permissions",
			mcp.WithDescription("检查当前凭据对指定资源是否拥有某权限"),
			mcp.WithString("permission", mcp.Required(), mcp.Description("权限名，如 network:read、network:authorize")),
			mcp.WithString("resource_type", mcp.Required(), mcp.Description("资源类型：org / network / network_group")),
			mcp.WithString("resource_id", mcp.Required(), mcp.Description("资源 ID")),
		),
		s.handleV2CheckPermissions,
	)

	// ============================================
	// Flow Rules（2026-06-15 起提供 Custom Flow Rules）
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_network_flow_rules",
			mcp.WithDescription("获取网络的流规则配置"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
		),
		s.handleV2NetworkFlowRules,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_network_flow_rules",
			mcp.WithDescription("更新网络的流规则，kind 为 custom 时写入 ZeroTier 规则源码（需 Scale/Enterprise 计划）"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("kind", mcp.Required(), mcp.Description("规则类型：custom / isolation")),
			mcp.WithString("source", mcp.Description("kind=custom 时的 ZeroTier 规则源码")),
			mcp.WithBoolean("enable_service_filter", mcp.Description("kind=isolation：是否只放行 allowed_services")),
			mcp.WithBoolean("block_non_ip", mcp.Description("kind=isolation：是否拦截非 IP 流量")),
			mcp.WithString("allowed_services", mcp.Description("kind=isolation：放行的端口列表，如 80/tcp,443/tcp")),
			mcp.WithString("excluded_device_ids", mcp.Description("kind=isolation：豁免隔离的设备 ID，多个用逗号分隔")),
		),
		s.handleV2UpdateNetworkFlowRules,
	)

	// ============================================
	// 批量成员操作
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_add_members",
			mcp.WithDescription("批量把设备加入网络"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("device_ids", mcp.Required(), mcp.Description("设备 ID（10 位十六进制），多个用逗号分隔")),
			mcp.WithString("names", mcp.Description("设备名称，与 device_ids 一一对应，多个用逗号分隔")),
			mcp.WithString("ipv4_assignments", mcp.Description("静态 IPv4 地址，多个用逗号分隔")),
			mcp.WithString("ipv6_assignments", mcp.Description("静态 IPv6 地址，多个用逗号分隔")),
			mcp.WithBoolean("active_bridge", mcp.Description("设备是否作为主动网桥")),
		),
		s.handleV2AddMembers,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_authorize_members",
			mcp.WithDescription("批量授权网络成员"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_ids", mcp.Required(), mcp.Description("成员/设备 ID，多个用逗号分隔")),
		),
		s.handleV2AuthorizeMembers,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_deauthorize_members",
			mcp.WithDescription("批量取消授权网络成员"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_ids", mcp.Required(), mcp.Description("成员/设备 ID，多个用逗号分隔")),
		),
		s.handleV2DeauthorizeMembers,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_reject_members",
			mcp.WithDescription("批量拒绝网络成员的加入申请"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_ids", mcp.Required(), mcp.Description("成员/设备 ID，多个用逗号分隔")),
		),
		s.handleV2RejectMembers,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_reject_member",
			mcp.WithDescription("拒绝单个网络成员的加入申请"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_id", mcp.Required(), mcp.Description("成员/设备 ID")),
		),
		s.handleV2RejectMember,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_remove_members",
			mcp.WithDescription("批量把设备从网络移除"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("device_ids", mcp.Required(), mcp.Description("设备 ID，多个用逗号分隔")),
		),
		s.handleV2RemoveMembers,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_network_member",
			mcp.WithDescription("更新网络成员的名称、描述、静态 IP 等属性"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("member_id", mcp.Required(), mcp.Description("成员/设备 ID")),
			mcp.WithString("name", mcp.Description("设备显示名")),
			mcp.WithString("description", mcp.Description("设备描述")),
			mcp.WithString("ipv4_assignments", mcp.Description("静态 IPv4 地址，多个用逗号分隔")),
			mcp.WithString("ipv6_assignments", mcp.Description("静态 IPv6 地址，多个用逗号分隔")),
			mcp.WithBoolean("active_bridge", mcp.Description("设备是否作为主动网桥")),
			mcp.WithBoolean("no_auto_assign_ips", mcp.Description("是否关闭自动分配 IP")),
		),
		s.handleV2UpdateNetworkMember,
	)

	// ============================================
	// 组织管理
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_org",
			mcp.WithDescription("获取组织详情"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2Org,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_create_org",
			mcp.WithDescription("创建组织"),
			mcp.WithString("name", mcp.Required(), mcp.Description("组织名称")),
		),
		s.handleV2CreateOrg,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_org",
			mcp.WithDescription("更新组织名称"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("name", mcp.Required(), mcp.Description("组织名称")),
		),
		s.handleV2UpdateOrg,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_org",
			mcp.WithDescription("删除组织（组织下的网络组与网络会一并删除）"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2DeleteOrg,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_org_network_groups",
			mcp.WithDescription("列出组织下的网络组"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithBoolean("stats", mcp.Description("包含统计信息")),
		),
		s.handleV2OrgNetworkGroups,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_org_subscription",
			mcp.WithDescription("获取组织的订阅与配额信息"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
		),
		s.handleV2OrgSubscription,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_invite_users",
			mcp.WithDescription("邀请用户加入组织"),
			mcp.WithString("org_id", mcp.Required(), mcp.Description("组织 ID")),
			mcp.WithString("emails", mcp.Required(), mcp.Description("被邀请人邮箱，多个用逗号分隔")),
		),
		s.handleV2InviteUsers,
	)

	// ============================================
	// 网络组与网络管理
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_network_group_networks",
			mcp.WithDescription("列出网络组内的网络"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
			mcp.WithBoolean("stats", mcp.Description("包含设备统计")),
		),
		s.handleV2NetworkGroupNetworks,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_network_group",
			mcp.WithDescription("更新网络组名称或描述"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
			mcp.WithString("name", mcp.Description("网络组名称")),
			mcp.WithString("description", mcp.Description("网络组描述")),
		),
		s.handleV2UpdateNetworkGroup,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_network_group",
			mcp.WithDescription("删除网络组（组内网络会一并删除）"),
			mcp.WithString("network_group_id", mcp.Required(), mcp.Description("网络组 ID")),
		),
		s.handleV2DeleteNetworkGroup,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_update_network",
			mcp.WithDescription("更新网络的名称、描述与配置"),
			mcp.WithString("network_id", mcp.Required(), mcp.Description("网络 ID")),
			mcp.WithString("name", mcp.Description("网络名称")),
			mcp.WithString("description", mcp.Description("网络描述")),
			mcp.WithString("v4_subnet", mcp.Description("IPv4 子网 CIDR，例如 192.168.192.0/24")),
			mcp.WithString("start_ip", mcp.Description("IPv4 分配池起始地址")),
			mcp.WithString("end_ip", mcp.Description("IPv4 分配池结束地址")),
			mcp.WithString("v6_subnet", mcp.Description("IPv6 子网 CIDR")),
			mcp.WithBoolean("private", mcp.Description("是否为私有网络")),
			mcp.WithBoolean("enable_broadcast", mcp.Description("是否启用广播")),
			mcp.WithNumber("mtu", mcp.Description("MTU")),
			mcp.WithNumber("multicast_limit", mcp.Description("组播限制")),
		),
		s.handleV2UpdateNetwork,
	)

	// ============================================
	// 当前用户（API key 持有者自身）
	// ============================================
	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_user",
			mcp.WithDescription("更新当前用户的姓名（API key 持有者自身）"),
			mcp.WithString("first_name", mcp.Description("名字")),
			mcp.WithString("last_name", mcp.Description("姓氏")),
		),
		s.handleV2UpdateUser,
	)

	s.mcpServer.AddTool(
		mcp.NewTool("zt_central_v2_delete_user",
			mcp.WithDescription("删除当前用户账号（不可恢复，会移除其在所有组织的成员身份）"),
		),
		s.handleV2DeleteUser,
	)
}

// ============================================
// Webhooks
// ============================================

// handleV2Webhooks 列出组织 Webhook
func (s *Server) handleV2Webhooks(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.ListWebhooksWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("列出 Webhook 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2Webhook 获取 Webhook 详情
func (s *Server) handleV2Webhook(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("webhook_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetWebhookWithResponse(ctx, id)
	if err != nil {
		return errorResult("获取 Webhook 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2CreateWebhook 创建 Webhook
func (s *Server) handleV2CreateWebhook(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	url, err := req.RequireString("url")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	events, err := req.RequireString("events")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	body := centralv2.CreateWebhookRequest{
		Url:       url,
		EventList: parseIPList(events),
	}
	if desc := req.GetString("description", ""); desc != "" {
		body.Description = &desc
	}

	resp, err := s.centralV2Client.CreateWebhookWithResponse(ctx, orgID, body)
	if err != nil {
		return errorResult("创建 Webhook 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2UpdateWebhook 更新 Webhook
func (s *Server) handleV2UpdateWebhook(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("webhook_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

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

// handleV2RotateWebhookSecret 轮换 Webhook 密钥
func (s *Server) handleV2RotateWebhookSecret(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("webhook_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	body := centralv2.RotateWebhookSecretRequest{}
	if hasArg(req, "overlap_hours") {
		hours := req.GetInt("overlap_hours", 24)
		body.OverlapHours = &hours
	}

	resp, err := s.centralV2Client.RotateWebhookSecretWithResponse(ctx, id, body)
	if err != nil {
		return errorResult("轮换 Webhook 密钥失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2DeleteWebhookSecret 提前作废旧密钥
func (s *Server) handleV2DeleteWebhookSecret(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("webhook_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeleteWebhookSecretWithResponse(ctx, id)
	if err != nil {
		return errorResult("作废 Webhook 旧密钥失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2DeleteWebhook 删除 Webhook
func (s *Server) handleV2DeleteWebhook(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("webhook_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeleteWebhookWithResponse(ctx, id)
	if err != nil {
		return errorResult("删除 Webhook 失败: %v", err), nil
	}
	return v2Result(resp)
}

// ============================================
// Service Accounts
// ============================================

// handleV2ServiceAccounts 列出服务账号
func (s *Server) handleV2ServiceAccounts(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.ListServiceAccountsWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("列出服务账号失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2ServiceAccount 获取服务账号详情
func (s *Server) handleV2ServiceAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("service_account_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetServiceAccountWithResponse(ctx, id)
	if err != nil {
		return errorResult("获取服务账号失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2CreateServiceAccount 创建服务账号
func (s *Server) handleV2CreateServiceAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	id, err := req.RequireString("id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	name, err := req.RequireString("name")
	if err != nil {
		return errorResult("%s", err.Error()), nil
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
}

// handleV2UpdateServiceAccount 更新服务账号
func (s *Server) handleV2UpdateServiceAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("service_account_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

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

// handleV2DeleteServiceAccount 删除服务账号
func (s *Server) handleV2DeleteServiceAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("service_account_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeleteServiceAccountWithResponse(ctx, id)
	if err != nil {
		return errorResult("删除服务账号失败: %v", err), nil
	}
	return v2Result(resp)
}

// ============================================
// API Keys
// ============================================

// handleV2ApiKey 获取 API Key 详情
func (s *Server) handleV2ApiKey(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("api_key_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetApiKeyWithResponse(ctx, id)
	if err != nil {
		return errorResult("获取 API Key 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2CreateApiKey 创建 API Key
func (s *Server) handleV2CreateApiKey(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("service_account_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	expiresRaw, err := req.RequireString("expires")
	if err != nil {
		return errorResult("%s", err.Error()), nil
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
}

// handleV2UpdateApiKey 更新 API Key 描述
func (s *Server) handleV2UpdateApiKey(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("api_key_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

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

// handleV2DeleteApiKey 删除 API Key
func (s *Server) handleV2DeleteApiKey(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("api_key_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeleteApiKeyWithResponse(ctx, id)
	if err != nil {
		return errorResult("删除 API Key 失败: %v", err), nil
	}
	return v2Result(resp)
}

// ============================================
// IAM / ReBAC
// ============================================

// v2IamRequest 从请求参数构造 IAM 请求体
func v2IamRequest(req mcp.CallToolRequest) (centralv2.IamRequest, error) {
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

// handleV2OrgIam 获取组织 IAM
func (s *Server) handleV2OrgIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetOrgIamWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("获取组织 IAM 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2OrgIamTree 获取组织 IAM 权限树
func (s *Server) handleV2OrgIamTree(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetOrgIamTreeWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("获取组织 IAM 树失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2AddOrgIam 授予组织角色
func (s *Server) handleV2AddOrgIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.AddOrgIamWithResponse(ctx, orgID, body)
	if err != nil {
		return errorResult("授予组织角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2RemoveOrgIam 撤销组织角色
func (s *Server) handleV2RemoveOrgIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.RemoveOrgIamWithResponse(ctx, orgID, body)
	if err != nil {
		return errorResult("撤销组织角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2ReplaceOrgIam 替换组织角色
func (s *Server) handleV2ReplaceOrgIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.ReplaceOrgIamWithResponse(ctx, orgID, body)
	if err != nil {
		return errorResult("替换组织角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2NetworkIam 获取网络 IAM
func (s *Server) handleV2NetworkIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetNetworkIamWithResponse(ctx, networkID)
	if err != nil {
		return errorResult("获取网络 IAM 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2AddNetworkIam 授予网络角色
func (s *Server) handleV2AddNetworkIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.AddNetworkIamWithResponse(ctx, networkID, body)
	if err != nil {
		return errorResult("授予网络角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2RemoveNetworkIam 撤销网络角色
func (s *Server) handleV2RemoveNetworkIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.RemoveNetworkIamWithResponse(ctx, networkID, body)
	if err != nil {
		return errorResult("撤销网络角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2ReplaceNetworkIam 替换网络角色
func (s *Server) handleV2ReplaceNetworkIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.ReplaceNetworkIamWithResponse(ctx, networkID, body)
	if err != nil {
		return errorResult("替换网络角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2NetworkGroupIam 获取网络组 IAM
func (s *Server) handleV2NetworkGroupIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetNetworkGroupIamWithResponse(ctx, id)
	if err != nil {
		return errorResult("获取网络组 IAM 失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2AddNetworkGroupIam 授予网络组角色
func (s *Server) handleV2AddNetworkGroupIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.AddNetworkGroupIamWithResponse(ctx, id, body)
	if err != nil {
		return errorResult("授予网络组角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2RemoveNetworkGroupIam 撤销网络组角色
func (s *Server) handleV2RemoveNetworkGroupIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.RemoveNetworkGroupIamWithResponse(ctx, id, body)
	if err != nil {
		return errorResult("撤销网络组角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2ReplaceNetworkGroupIam 替换网络组角色
func (s *Server) handleV2ReplaceNetworkGroupIam(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	body, err := v2IamRequest(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.ReplaceNetworkGroupIamWithResponse(ctx, id, body)
	if err != nil {
		return errorResult("替换网络组角色失败: %v", err), nil
	}
	return v2Result(resp)
}

// ============================================
// 主体搜索与权限检查
// ============================================

// handleV2SearchPrincipals 搜索主体
func (s *Server) handleV2SearchPrincipals(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	search, err := req.RequireString("search")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	params := &centralv2.SearchPrincipalsParams{Search: search}
	resp, err := s.centralV2Client.SearchPrincipalsWithResponse(ctx, orgID, params)
	if err != nil {
		return errorResult("搜索主体失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2CheckPermissions 检查权限
func (s *Server) handleV2CheckPermissions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

// handleV2NetworkFlowRules 获取流规则
func (s *Server) handleV2NetworkFlowRules(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetNetworkFlowRulesWithResponse(ctx, networkID)
	if err != nil {
		return errorResult("获取流规则失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2UpdateNetworkFlowRules 更新流规则
func (s *Server) handleV2UpdateNetworkFlowRules(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	kind, err := req.RequireString("kind")
	if err != nil {
		return errorResult("%s", err.Error()), nil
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

// parseAllowedServices 解析 "80/tcp,443/tcp" 形式的端口列表。
// protocol 支持 tcp/udp/icmp，映射为 IP 协议号；ports 保持 ZeroTier 的
// 单端口、范围或逗号分隔写法。
func parseAllowedServices(s string) ([]centralv2.FlowRuleIsolationAllowedPorts, error) {
	items := parseIPList(s)
	if len(items) == 0 {
		return nil, errAllowedSvcsEmpty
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

// ============================================
// 批量成员操作
// ============================================

// handleV2AddMembers 批量加入设备
func (s *Server) handleV2AddMembers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	deviceIDs, err := req.RequireString("device_ids")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	ids := parseIPList(deviceIDs)
	if len(ids) == 0 {
		return errorResult("%s", errDeviceIDsEmpty), nil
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
}

// splitOrEmpty 逗号分隔后去除空白项
func splitOrEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return parseIPList(s)
}

// handleV2AuthorizeMembers 批量授权
func (s *Server) handleV2AuthorizeMembers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, memberIDs, err := v2MemberIDs(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.AuthorizeNetworkMembersWithResponse(ctx, networkID, memberIDs)
	if err != nil {
		return errorResult("批量授权失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2DeauthorizeMembers 批量取消授权
func (s *Server) handleV2DeauthorizeMembers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, memberIDs, err := v2MemberIDs(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeauthorizeNetworkMembersWithResponse(ctx, networkID, memberIDs)
	if err != nil {
		return errorResult("批量取消授权失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2RejectMembers 批量拒绝
func (s *Server) handleV2RejectMembers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, memberIDs, err := v2MemberIDs(req)
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.RejectNetworkMembersWithResponse(ctx, networkID, memberIDs)
	if err != nil {
		return errorResult("批量拒绝失败: %v", err), nil
	}
	return v2Result(resp)
}

// v2MemberIDs 读取 network_id 与逗号分隔的 member_ids
func v2MemberIDs(req mcp.CallToolRequest) (string, centralv2.AuthorizeNetworkMembersJSONBody, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return "", nil, err
	}
	raw, err := req.RequireString("member_ids")
	if err != nil {
		return "", nil, err
	}

	ids := parseIPList(raw)
	if len(ids) == 0 {
		return "", nil, errMemberIDsEmpty
	}
	return networkID, ids, nil
}

// handleV2RejectMember 拒绝单个成员
func (s *Server) handleV2RejectMember(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	memberID, err := req.RequireString("member_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.RejectNetworkMemberWithResponse(ctx, networkID, memberID)
	if err != nil {
		return errorResult("拒绝成员失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2RemoveMembers 批量移除设备
func (s *Server) handleV2RemoveMembers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	deviceIDs, err := req.RequireString("device_ids")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	ids := parseIPList(deviceIDs)
	if len(ids) == 0 {
		return errorResult("%s", errDeviceIDsEmpty), nil
	}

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

// handleV2UpdateNetworkMember 更新成员属性
func (s *Server) handleV2UpdateNetworkMember(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	networkID, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	memberID, err := req.RequireString("member_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	body := centralv2.UpdateMemberRequest{}
	if name := req.GetString("name", ""); name != "" {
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
}

// ============================================
// 组织管理
// ============================================

// handleV2Org 获取组织详情
func (s *Server) handleV2Org(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetOrgWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("获取组织失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2CreateOrg 创建组织
func (s *Server) handleV2CreateOrg(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.CreateOrgWithResponse(ctx, centralv2.CreateOrgRequest{Name: name})
	if err != nil {
		return errorResult("创建组织失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2UpdateOrg 更新组织
func (s *Server) handleV2UpdateOrg(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	name, err := req.RequireString("name")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.UpdateOrgWithResponse(ctx, orgID, centralv2.UpdateOrgRequest{Name: &name})
	if err != nil {
		return errorResult("更新组织失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2DeleteOrg 删除组织
func (s *Server) handleV2DeleteOrg(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeleteOrgWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("删除组织失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2OrgNetworkGroups 列出组织的网络组
func (s *Server) handleV2OrgNetworkGroups(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	params := &centralv2.ListOrgNetworkGroupsParams{}
	if v := parseBool(req, "stats"); v != nil {
		params.Stats = v
	}

	resp, err := s.centralV2Client.ListOrgNetworkGroupsWithResponse(ctx, orgID, params)
	if err != nil {
		return errorResult("列出网络组失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2OrgSubscription 获取组织订阅信息
func (s *Server) handleV2OrgSubscription(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.GetOrgSubscriptionWithResponse(ctx, orgID)
	if err != nil {
		return errorResult("获取组织订阅失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2InviteUsers 邀请用户
func (s *Server) handleV2InviteUsers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgID, err := req.RequireString("org_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}
	raw, err := req.RequireString("emails")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	emails := splitOrEmpty(raw)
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
}

// ============================================
// 网络组与网络管理
// ============================================

// handleV2NetworkGroupNetworks 列出网络组内的网络
func (s *Server) handleV2NetworkGroupNetworks(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	params := &centralv2.ListNetworkGroupNetworksParams{}
	if v := parseBool(req, "stats"); v != nil {
		params.Stats = v
	}

	resp, err := s.centralV2Client.ListNetworkGroupNetworksWithResponse(ctx, id, params)
	if err != nil {
		return errorResult("列出网络组网络失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2UpdateNetworkGroup 更新网络组
func (s *Server) handleV2UpdateNetworkGroup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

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

// handleV2DeleteNetworkGroup 删除网络组
func (s *Server) handleV2DeleteNetworkGroup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_group_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	resp, err := s.centralV2Client.DeleteNetworkGroupWithResponse(ctx, id)
	if err != nil {
		return errorResult("删除网络组失败: %v", err), nil
	}
	return v2Result(resp)
}

// handleV2UpdateNetwork 更新网络
func (s *Server) handleV2UpdateNetwork(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("network_id")
	if err != nil {
		return errorResult("%s", err.Error()), nil
	}

	body := centralv2.UpdateNetworkRequest{}
	if name := req.GetString("name", ""); name != "" {
		body.Name = &name
	}
	if desc := req.GetString("description", ""); desc != "" {
		body.Description = &desc
	}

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

// ============================================
// 当前用户
// ============================================

// handleV2UpdateUser 更新当前用户的姓名
func (s *Server) handleV2UpdateUser(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
}

// handleV2DeleteUser 删除当前用户账号
func (s *Server) handleV2DeleteUser(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	resp, err := s.centralV2Client.DeleteUserWithResponse(ctx)
	if err != nil {
		return errorResult("删除用户失败: %v", err), nil
	}
	return v2Result(resp)
}
