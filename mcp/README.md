# MCP - Model Context Protocol 集成

为 ZeroTier SDK 提供 MCP 服务支持，可与 Claude、Cursor 等 AI 工具集成。

## 安装

### 方式一：使用安装脚本（推荐）

**Linux/macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/fromsko/zerotier-sdk/main/scripts/install-mcp.sh | bash
# 或指定版本
curl -fsSL https://raw.githubusercontent.com/fromsko/zerotier-sdk/main/scripts/install-mcp.sh | bash -s v1.1.0
```

**Windows (PowerShell):**

```powershell
Invoke-WebRequest -Uri "https://raw.githubusercontent.com/fromsko/zerotier-sdk/main/scripts/install-mcp.ps1" -OutFile install-mcp.ps1
.\install-mcp.ps1
```

### 方式二：手动下载

从 [Releases](https://github.com/fromsko/zerotier-sdk/releases) 页面下载对应平台的二进制文件。

### 方式三：从源码构建

```bash
git clone https://github.com/fromsko/zerotier-sdk.git
cd zerotier-sdk
make build-mcp
# 二进制文件在 dist/ 目录
```

## 快速开始

```go
package main

import (
    "log"
    "github.com/fromsko/zerotier-sdk/mcp"
)

func main() {
    // 创建 MCP 服务（仅本地 API）
    s := mcp.New("zerotier", "1.1.0")

    // 启动服务
    if err := s.ServeStdio(); err != nil {
        log.Fatal(err)
    }
}
```

## 配置选项

```go
// 同时启用本地和云端 API
s := mcp.New("zerotier", "1.1.0",
    mcp.WithCentralToken("your_api_token"),
    mcp.WithCentralV2Token("your_service_account_token"),
)

// 自定义客户端
s := mcp.New("zerotier", "1.1.0",
    mcp.WithLocalClient(myLocalClient),
    mcp.WithCentralClient(myCentralClient),
)
```

## 可用工具

### 本地 API

| 工具                 | 描述                   |
| -------------------- | ---------------------- |
| `zt_status`          | 获取节点状态           |
| `zt_networks`        | 列出已加入的网络       |
| `zt_network_info`    | 获取网络详情           |
| `zt_update_network`  | 更新网络设置           |
| `zt_join`            | 加入网络               |
| `zt_leave`           | 离开网络               |
| `zt_peers`           | 列出 Peers             |
| `zt_peer_info`       | 获取 Peer 详情         |

#### 节点配置与健康检查

| 工具                 | 描述                       |
| -------------------- | -------------------------- |
| `zt_config`          | 获取本地配置（local.conf） |
| `zt_update_settings` | 更新 settings 段           |
| `zt_health`          | 健康状态（探活用）         |

#### Moon 根服务器管理

| 工具              | 描述             |
| ----------------- | ---------------- |
| `zt_moons`        | 列出已加入的 Moon |
| `zt_moon_info`    | Moon 详情        |
| `zt_orbit_moon`   | 加入 Moon        |
| `zt_deorbit_moon` | 离开 Moon        |

#### 本地控制器（需本机自托管 ZeroTier 控制器）

| 工具                            | 描述                     |
| ------------------------------- | ------------------------ |
| `zt_controller_status`          | 获取控制器状态           |
| `zt_controller_networks`        | 列出控制器管理的网络     |
| `zt_controller_network_info`    | 获取网络配置详情         |
| `zt_controller_members`         | 列出网络成员             |
| `zt_controller_member_info`     | 获取成员详情             |
| `zt_controller_create_network`  | 创建网络                 |
| `zt_controller_update_network`  | 更新网络配置             |
| `zt_controller_delete_network`  | 删除网络                 |
| `zt_controller_update_member`   | 更新成员配置             |
| `zt_controller_delete_member`   | 删除成员                 |

### 云端 API（Central v1，需配置 ZT_CENTRAL_TOKEN）

| 工具                                          | 描述                      |
| --------------------------------------------- | ------------------------- |
| `zt_central_networks`                         | 列出云端网络              |
| `zt_central_network_info`                     | 网络详情                  |
| `zt_central_create_network`                   | 创建网络                  |
| `zt_central_update_network`                   | 更新网络                  |
| `zt_central_delete_network`                   | 删除网络                  |
| `zt_central_members`                          | 列出网络成员              |
| `zt_central_member_info`                      | 成员详情                  |
| `zt_central_authorize`                        | 授权成员                  |
| `zt_central_deauthorize`                      | 取消授权                  |
| `zt_central_authorize_with_ip`                | 授权并设置 IP/名称        |
| `zt_central_set_name`                         | 设置成员名称              |
| `zt_central_set_ip`                           | 设置成员 IP               |
| `zt_central_delete_member`                    | 删除成员                  |
| `zt_central_organization`                     | 组织信息（当前组织）      |
| `zt_central_organization_members`             | 组织成员列表（需 org_id） |
| `zt_central_invitations`                      | 邀请列表                  |
| `zt_central_create_invitation`                | 创建邀请                  |
| `zt_central_accept_invitation`                | 接受邀请                  |
| `zt_central_decline_invitation`               | 拒绝邀请                  |
| `zt_central_user`                             | 用户信息（需 user_id）    |
| `zt_central_random_token`                     | 获取随机 Token            |
| `zt_central_create_token`                     | 创建用户 Token            |
| `zt_central_delete_token`                     | 删除用户 Token            |
| `zt_central_set_network_user_permissions`     | 设置网络用户权限          |

### Central V2 工具（需配置 ZT_CENTRAL_V2_TOKEN）

#### 组织与网络组

| 工具                              | 描述                     |
| --------------------------------- | ------------------------ |
| `zt_central_v2_orgs`              | 列出组织                 |
| `zt_central_v2_org`               | 组织详情                 |
| `zt_central_v2_create_org`        | 创建组织                 |
| `zt_central_v2_update_org`        | 更新组织名称             |
| `zt_central_v2_delete_org`        | 删除组织                 |
| `zt_central_v2_org_network_groups`| 列出组织下的网络组       |
| `zt_central_v2_org_subscription`  | 组织订阅与配额           |
| `zt_central_v2_invite_users`      | 邀请用户加入组织         |
| `zt_central_v2_network_groups`    | 网络组列表               |
| `zt_central_v2_network_group`     | 网络组详情               |
| `zt_central_v2_create_network_group` | 创建网络组            |
| `zt_central_v2_update_network_group` | 更新网络组           |
| `zt_central_v2_delete_network_group` | 删除网络组           |
| `zt_central_v2_network_group_networks` | 网络组内的网络      |

#### 网络与成员

| 工具                              | 描述                     |
| --------------------------------- | ------------------------ |
| `zt_central_v2_networks`          | 网络列表                 |
| `zt_central_v2_network`           | 网络详情                 |
| `zt_central_v2_create_network`    | 创建网络                 |
| `zt_central_v2_update_network`    | 更新网络名称、描述与配置 |
| `zt_central_v2_delete_network`    | 删除网络                 |
| `zt_central_v2_network_members`   | 成员列表                 |
| `zt_central_v2_network_member`    | 成员详情                 |
| `zt_central_v2_update_network_member` | 更新成员属性         |
| `zt_central_v2_add_members`       | 批量把设备加入网络       |
| `zt_central_v2_remove_members`    | 批量移除设备             |
| `zt_central_v2_authorize_member`  | 授权单个成员             |
| `zt_central_v2_authorize_members` | 批量授权成员             |
| `zt_central_v2_deauthorize_member`| 取消授权单个成员         |
| `zt_central_v2_deauthorize_members` | 批量取消授权           |
| `zt_central_v2_reject_member`     | 拒绝单个成员的加入申请   |
| `zt_central_v2_reject_members`    | 批量拒绝加入申请         |

#### Webhooks（2026-05-06 起提供）

| 工具                                  | 描述                 |
| ------------------------------------- | -------------------- |
| `zt_central_v2_webhooks`              | 列出组织的 Webhook   |
| `zt_central_v2_webhook`               | Webhook 详情         |
| `zt_central_v2_create_webhook`        | 创建 Webhook         |
| `zt_central_v2_update_webhook`        | 更新 Webhook         |
| `zt_central_v2_delete_webhook`        | 删除 Webhook         |
| `zt_central_v2_rotate_webhook_secret` | 轮换签名密钥         |
| `zt_central_v2_delete_webhook_secret` | 提前作废旧密钥       |

#### Service Accounts 与 API Keys

| 工具                                      | 描述               |
| ----------------------------------------- | ------------------ |
| `zt_central_v2_service_accounts`          | 列出服务账号       |
| `zt_central_v2_service_account`           | 服务账号详情       |
| `zt_central_v2_create_service_account`    | 创建服务账号       |
| `zt_central_v2_update_service_account`    | 更新服务账号       |
| `zt_central_v2_delete_service_account`    | 删除服务账号       |
| `zt_central_v2_api_key`                   | API Key 详情       |
| `zt_central_v2_create_api_key`            | 创建 API Key       |
| `zt_central_v2_update_api_key`            | 更新 API Key 描述  |
| `zt_central_v2_delete_api_key`            | 删除 API Key       |

#### IAM / ReBAC（组织、网络组、网络三层）

| 工具                                  | 描述                     |
| ------------------------------------- | ------------------------ |
| `zt_central_v2_org_iam`               | 组织角色分配             |
| `zt_central_v2_org_iam_tree`          | 组织权限树               |
| `zt_central_v2_add_org_iam`           | 授予组织角色             |
| `zt_central_v2_remove_org_iam`        | 撤销组织角色             |
| `zt_central_v2_replace_org_iam`       | 替换组织角色             |
| `zt_central_v2_network_iam`           | 网络角色分配             |
| `zt_central_v2_add_network_iam`       | 授予网络角色             |
| `zt_central_v2_remove_network_iam`    | 撤销网络角色             |
| `zt_central_v2_replace_network_iam`   | 替换网络角色             |
| `zt_central_v2_network_group_iam`     | 网络组角色分配           |
| `zt_central_v2_add_network_group_iam` | 授予网络组角色           |
| `zt_central_v2_remove_network_group_iam` | 撤销网络组角色        |
| `zt_central_v2_replace_network_group_iam` | 替换网络组角色       |
| `zt_central_v2_search_principals`     | 按邮箱搜索主体           |
| `zt_central_v2_check_permissions`     | 检查凭据对资源的权限     |

#### Flow Rules（2026-06-15 起提供 Custom Flow Rules）

| 工具                                      | 描述                 |
| ----------------------------------------- | -------------------- |
| `zt_central_v2_network_flow_rules`        | 获取流规则配置       |
| `zt_central_v2_update_network_flow_rules` | 更新流规则（custom / isolation） |

#### 当前用户（API key 持有者自身）

| 工具                       | 描述                             |
| -------------------------- | -------------------------------- |
| `zt_central_v2_user`       | 更新当前用户的姓名               |
| `zt_central_v2_delete_user`| 删除当前用户账号（不可恢复）     |

### 批量与排行榜（Central v1）

| 工具                         | 描述                    |
| ---------------------------- | ----------------------- |
| `zt_central_batch_authorize`     | 批量授权成员            |
| `zt_central_batch_deauthorize`   | 批量取消授权            |
| `zt_central_batch_delete`        | 批量删除成员            |
| `zt_central_batch_rename`        | 批量重命名（支持模板）  |
| `zt_central_batch_set_ip`        | 批量设置 IP             |
| `zt_central_members_rank`        | 成员排行榜/按字段排序   |

## Claude Desktop 配置

编辑 `claude_desktop_config.json`（或 Cursor / Cherry Studio 等对应配置）：

```json
{
  "mcpServers": {
    "zerotier": {
      "command": "/path/to/zerotier-mcp",
      "env": {
        "ZT_CENTRAL_TOKEN": "your_api_token",
        "ZT_CENTRAL_V2_TOKEN": "your_service_account_token",
        "ZT_LOCAL_TOKEN": "your_local_token"
      }
    }
  }
}
```

## 构建 MCP 服务

```bash
cd cmd/mcp
go build -o zerotier-mcp
```

## 本地构建

使用 Makefile 快速构建：

```bash
# 构建所有平台
make build-mcp

# 构建特定平台
make build-mcp-linux
make build-mcp-darwin
make build-mcp-windows
```

## 环境变量

| 变量                  | 说明                       | 必需 |
| --------------------- | -------------------------- | ---- |
| `ZT_CENTRAL_TOKEN`    | Central v1 API Token       | 否   |
| `ZT_CENTRAL_V2_TOKEN` | Central V2 Service Account | 否   |
| `ZT_LOCAL_TOKEN`      | 本地节点 API Token         | 否   |

## 故障排除

### 权限错误

```bash
chmod +x zerotier-mcp-linux-amd64
```

### 验证完整性

```bash
sha256sum -c SHA256SUMS
```

### 测试连接

```bash
export ZT_CENTRAL_TOKEN="your_token"
export ZT_CENTRAL_V2_TOKEN="your_v2_token"
export ZT_LOCAL_TOKEN="your_local_token"
./zerotier-mcp-linux-amd64
# 按 Ctrl+C 退出
```
