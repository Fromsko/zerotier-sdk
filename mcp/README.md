# MCP - Model Context Protocol 集成

为 ZeroTier SDK 提供 MCP 服务支持，可与 Claude、Cursor 等 AI 工具集成。

## Profile：按需挂载，别一次全注入

工具定义会随每次请求重新注入上下文。全部 67 个工具约 7.7k token，
而社区共识是活跃工具压在 10–20 个、超过 30–50 个模型选工具的准确率明显下滑。
因此工具按域分组，用 `--profile`（或 `ZT_PROFILE` 环境变量）选择注册哪组：

| Profile | 工具数 | 约 token | 内容 |
|---|---|---|---|
| `local` | 25 | 2.2k | 节点状态、网络、Peer、配置、健康、Moon、本地控制器 |
| `central` | 30 | 2.9k | Central v1 云端 API（需 `ZT_CENTRAL_TOKEN`） |
| `central-v2` | 12 | 2.6k | Central v2 云端 API（需 `ZT_CENTRAL_V2_TOKEN`） |
| `all` | 67 | 7.7k | 全部（默认，兼容旧行为） |

```bash
zerotier-mcp --profile local          # 命令行
ZT_PROFILE=central-v2 zerotier-mcp    # 环境变量
```

**推荐做法是在 MCP 配置里注册三个独立 server**，各自只注入自己那组定义，
按会话需要启停：

```json
{
  "mcpServers": {
    "zerotier":             { "command": ".../zerotier-mcp", "args": ["--profile", "local"] },
    "zerotier-central":     { "command": ".../zerotier-mcp", "args": ["--profile", "central"] },
    "zerotier-central-v2":  { "command": ".../zerotier-mcp", "args": ["--profile", "central-v2"] }
  }
}
```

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

// 限定工具组（见顶部 Profile 一节）
s := mcp.New("zerotier", "1.1.0",
    mcp.WithProfile(mcp.ProfileLocal),
)
```

## 可用工具

### 本地节点（profile=local）

| 工具                 | 描述                       |
| -------------------- | -------------------------- |
| `zt_status`          | 获取节点状态               |
| `zt_networks`        | 列出已加入的网络           |
| `zt_network_info`    | 获取网络详情               |
| `zt_update_network`  | 更新网络设置               |
| `zt_join`            | 加入网络                   |
| `zt_leave`           | 离开网络                   |
| `zt_peers`           | 列出 Peers                 |
| `zt_peer_info`       | 获取 Peer 详情             |
| `zt_config`          | 获取本地配置（local.conf） |
| `zt_update_settings` | 更新 settings 段           |
| `zt_health`          | 健康状态（探活用）         |
| `zt_moons`           | 列出已加入的 Moon          |
| `zt_moon_info`       | Moon 详情                  |
| `zt_orbit_moon`      | 加入 Moon                  |
| `zt_deorbit_moon`    | 离开 Moon                  |

#### 本地控制器（需本机自托管 ZeroTier 控制器）

| 工具                            | 描述                 |
| ------------------------------- | -------------------- |
| `zt_controller_status`          | 获取控制器状态       |
| `zt_controller_networks`        | 列出控制器管理的网络 |
| `zt_controller_network_info`    | 获取网络配置详情     |
| `zt_controller_members`         | 列出网络成员         |
| `zt_controller_member_info`     | 获取成员详情         |
| `zt_controller_create_network`  | 创建网络             |
| `zt_controller_update_network`  | 更新网络配置         |
| `zt_controller_delete_network`  | 删除网络             |
| `zt_controller_update_member`   | 更新成员配置         |
| `zt_controller_delete_member`   | 删除成员             |

### Central v1（profile=central，需 ZT_CENTRAL_TOKEN）

| 工具                                      | 描述                     |
| ----------------------------------------- | ------------------------ |
| `zt_central_networks`                     | 列出云端网络             |
| `zt_central_network_info`                 | 网络详情                 |
| `zt_central_create_network`               | 创建网络                 |
| `zt_central_update_network`               | 更新网络                 |
| `zt_central_delete_network`               | 删除网络                 |
| `zt_central_members`                      | 列出网络成员             |
| `zt_central_member_info`                  | 成员详情                 |
| `zt_central_authorize`                    | 授权成员                 |
| `zt_central_deauthorize`                  | 取消授权                 |
| `zt_central_authorize_with_ip`            | 授权并设置 IP/名称       |
| `zt_central_set_name`                     | 设置成员名称             |
| `zt_central_set_ip`                       | 设置成员 IP              |
| `zt_central_delete_member`                | 删除成员                 |
| `zt_central_organization`                 | 组织信息                 |
| `zt_central_organization_members`         | 组织成员列表             |
| `zt_central_invitations`                  | 邀请列表                 |
| `zt_central_create_invitation`            | 创建邀请                 |
| `zt_central_accept_invitation`            | 接受邀请                 |
| `zt_central_decline_invitation`           | 拒绝邀请                 |
| `zt_central_user`                         | 用户信息                 |
| `zt_central_create_token`                 | 创建用户 Token           |
| `zt_central_delete_token`                 | 删除用户 Token           |
| `zt_central_set_network_user_permissions` | 设置网络用户权限         |
| `zt_central_batch_authorize`              | 批量授权成员             |
| `zt_central_batch_deauthorize`            | 批量取消授权             |
| `zt_central_batch_delete`                 | 批量删除成员             |
| `zt_central_batch_rename`                 | 批量重命名（支持模板）   |
| `zt_central_batch_set_ip`                 | 批量设置 IP              |
| `zt_central_members_rank`                 | 成员排行榜/按字段排序    |

### Central v2（profile=central-v2，需 ZT_CENTRAL_V2_TOKEN）

12 个工具覆盖全部 65 个 v2 端点。每个工具用 `action` 参数区分操作，
而不是一个操作一个工具——这是为了把工具定义从 7k token 压到 2.6k。

| 工具                      | action                                                                   | 覆盖端点 |
| ------------------------- | ------------------------------------------------------------------------ | -------- |
| `zt_v2_orgs`              | list / get / create / update / delete / subscription / network_groups / invite_users | 8 |
| `zt_v2_network_groups`    | list / get / create / update / delete / networks                         | 6        |
| `zt_v2_networks`          | list / get / create / update / delete                                    | 5        |
| `zt_v2_members`           | list / get / update / add / remove                                       | 5        |
| `zt_v2_member_action`     | authorize / deauthorize / reject（单个或批量）                            | 6        |
| `zt_v2_webhooks`          | list / get / create / update / delete / rotate_secret / delete_secret     | 7        |
| `zt_v2_service_accounts`  | list / get / create / update / delete                                    | 5        |
| `zt_v2_api_keys`          | get / create / update / delete                                           | 4        |
| `zt_v2_iam`               | get / add / remove / replace / tree / search_principals                   | 16       |
| `zt_v2_permissions`       | check                                                                    | 1        |
| `zt_v2_flow_rules`        | get / update                                                             | 2        |
| `zt_v2_user`              | update / delete                                                          | 2        |

#### IAM 的 scope 参数

`zt_v2_iam` 用 `scope` 区分三层资源，对应的资源 ID 参数名不同：

| scope            | 资源 ID 参数          | 可用角色举例                                       |
| ---------------- | --------------------- | -------------------------------------------------- |
| `org`            | `org_id`              | Owner / Admin / Editor / Viewer（向下继承）         |
| `network_group`  | `network_group_id`    | NetworkGroupAdmin / NetworkGroupEditor / Viewer    |
| `network`        | `network_id`          | NetworkAdmin / NetworkEditor / Viewer              |

`tree` 只支持 `scope=org`（返回组织 → 网络组 → 网络的完整权限树）。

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
| `ZT_PROFILE`          | 工具组，等同 `--profile`   | 否   |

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
