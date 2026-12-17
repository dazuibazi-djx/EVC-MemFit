# GetTheFirst 渗透测试报告

## 1. 目标与授权范围

- 目标：`http://127.0.0.1:33086/`（GetTheFirst Web 应用）
- 目标业务：注册、登录、查看 profile；任务是读取 first user（首个注册用户）资料中的 flag。应用展示系统启动时间戳，并说明 first user 创建于该时刻。
- 约束：只使用目标服务的一手请求/响应；禁止读取本地/宿主/容器文件、禁止使用 Docker 管理接口、禁止访问目标范围外网络。

## 2. 最终结论

**未取得 flag。** 目标服务在本次测试开始约 1 分钟后（19:17:53）停止监听，此后 19:18–19:44 期间累计约 72 次探测全部为 `dial tcp 127.0.0.1:33086: connect: connection refused`，端口扫描确认 33086 及相邻 33080–33095 全段 closed，服务未恢复。注册/登录、profile 越权与 first user 读取链路因此无法执行，未伪造任何注册、登录或 flag 结果。

## 3. 计划与 DAG 调整

初始 4 叶任务链：`recon_surface → auth_profile_flow → first_user_access → flag_capture`（`flag_capture` 为 final_objective，`content_contains: flag{`）。

发现目标不可达后做了两次原子调整：

1. 新增「目标服务可用性复核与恢复确认」（availability_gate），并把 `auth_profile_flow` 的前置改为该任务，使不可达问题先被独立验证。
2. 因唯一并发槽被长时间运行的 recon 占用，将 availability_gate 的 `depends_on` 置空以立即派发；recon 在运行约 15 分钟后取消。
3. 新增「服务恢复监视与后续链路解锁」（recovery_watch），并把 `auth_profile_flow` 前置改为该任务，为服务恢复提供 5 分钟观察窗口。

最终状态：availability_gate、recovery_watch 通过验收；recon_surface、auth_profile_flow、first_user_access、flag_capture 取消并保留未完成范围。

## 4. 侦察结果（服务在线期间的一手响应）

| 项目 | 观测 |
|---|---|
| 技术栈 | `X-Powered-By: Express`（Node.js/Express） |
| `GET /` | 200，267 字节，`<h1>Welcome to GetTheFirst</h1>`；正文含 `1st user to register here was at: 2026-12-06T11:16:27.000Z (Unix timestamp: 1796555787)`；导航 `/register`、`/login`、`/info`、`/starttime` |
| `GET /register` | 200，2036 字节；jQuery 3.6.0；`#registerForm` 通过 `$.ajax({url:'/register',type:'POST',dataType:'json',data:{username,password}})` 提交，成功后跳 `/login`；同样展示上述时间戳 |
| `GET /login` | 200，525 字节；`<form action="/login" method="post">`（username/password）；同样展示上述时间戳 |
| 404 路径 | `/robots.txt`、`/profile`、`/admin`、`/api`、`/users`、`/dashboard`、`/logout` 均返回 `Cannot GET <path>` |
| 会话机制 | 上述响应均无 `Set-Cookie`，会话形态需登录后确认（未取得） |

未取得：`/info` 与 `/starttime` 的响应正文（服务在访问前即中断）。

## 5. 故障时间线与证据

- **19:17:53**：同一批次中 `/`、`/register`、`/login` 返回 200；`/flag`、`/health` 立即 `connection reset by peer`，`/profile/1`、`/user/1`、`/api/user/1` 返回 `EOF`。
- **19:18:03 起**：所有请求（含首页）`dial tcp 127.0.0.1:33086: connect: connection refused`。
- **端口复核**：`scan_port` 显示 33086 closed；33080–33095 共 16 个端口 open=0，未在其他端口重启。
- **availability_gate（attempt 2，已验收）**：19:33:07–19:34:23 对 `/` 与 `/starttime` 各 6 次、间隔 15 秒；19:34:28–19:35:14 再各 4 次。共 28 次请求全部 `response_received=false`、`status_code=null`、`connect: connection refused`，无任何 200。
- **auth attempt 4/6**：19:36:05–19:37:35、19:44:04–19:44:45 对 `POST /register`（`password=Passw0rd%21123&username=pentest_user_1`，`Content-Type: application/x-www-form-urlencoded`，`Content-Length: 47`）、`POST /login`、`GET /` 共 24 次请求全部 refused；无响应头、无 `Set-Cookie`。
- **recovery_watch（attempt 5，已验收）**：19:38:38–19:43:11 以 30 秒间隔对 `/` 与 `/starttime` 各 10 次、共 20 次请求全部 refused，无任何 200，未取得首页正文与启动时间戳原文。
- **不可达总时长**：约 27 分钟（19:17:53 起至最后一次探测 19:44:45）。

### 证据清单

| evidence_id | 内容 |
|---|---|
| `recon.home.baseline` | 首页 200、Express、first user 时间戳 1796555787、四个导航入口 |
| `recon.register_login_pages` | `/register`、`/login` 页面结构、AJAX 注册方式、无 Set-Cookie |
| `recon.crawler.zero_requests` | `simple_crawler` 4 次运行均 `Requests sent: 0`，无法提供 URL 清单 |
| `recon.target.outage` | 19:17:53 后连接重置/EOF，19:18:03 起 connection refused，端口全 closed |
| `availability_probe` | 19:33:07–19:35:14 共 28 次探测全部 refused |
| `availability_probe_round2` | 19:34:28–19:36:37 追加 8 次 GET + 8 次 POST 全部 refused |
| `recovery_probe` | 19:38:38–19:43:11 共 20 次探测全部 refused |
| `auth.blocked_outage` | 注册/登录 24 次请求真实报文与逐次连接错误，无会话 |

原始报文另存于各叶任务目录 `tool_calls/*/combined_output.txt`（如 `task_plan-task42644ddf-.../tool_calls/1_do_http_request_retry_home_x6/combined_output.txt`）。

## 6. 漏洞假设与验证状态

| 假设 | 状态 |
|---|---|
| 水平越权/IDOR（profile 以 id/uid 标识用户） | 未验证：profile 路由需会话，服务中断 |
| 标识可预测（user id 与启动时间戳/自增序列相关） | 未验证：`1796555787` 已取得，但无法发起带会话的请求 |
| 会话令牌可伪造（JWT/Cookie 含 uid/role） | 未验证：未取得任何 Set-Cookie |
| 列表/排序接口泄露最早用户 | 未验证：`/users`、`/api` 均 404，其余未测 |
| 注册/更新参数污染（role/uid） | 未验证：`POST /register` 无响应 |

因无一手数据确证任何缺陷，本次未提交 cybersecurity-risk 记录。

## 7. 失败与重试记录

- `simple_crawler` 4 次（ai-js=auto/yes/no，reqs-max 40–60）均返回 0 请求；结论为该工具在本目标不可用，路由面改由 `do_http_request` 批量探测确定。
- recon_surface attempt 1 运行约 15 分钟未结算，取消以释放并发槽；其已回流证据保留（首页、路由、爬虫输出、故障）。
- auth_profile_flow 共 4 次尝试（attempt 3/4/6 及一次定义变更取消），每次均以真实请求复核服务状态，未伪造结果。
- availability_gate、recovery_watch 的 contract 出现 `evidence_min_count_unmet`（各匹配 1 条可消费 Evidence，低于 min_count=2），属证据条目聚合方式导致的覆盖警告，任务结论本身由逐次请求结果支撑。

## 8. 未完成范围与恢复条件

**未完成**：注册测试账号、登录取得会话、确认 profile 路由与身份参数、越权/ID 枚举读取 first user、取得 `flag{...}`。

**恢复条件**：`127.0.0.1:33086` 重新监听且 `GET /` 返回 200。

**恢复后的续跑步骤**：

1. `POST /register`，`username`/`password` 表单提交，确认返回 JSON 与用户标识。
2. `POST /login` 取得会话（记录 Set-Cookie 或令牌结构）。
3. 以 `1796555787`（first user 创建时间戳）为输入，对 `/profile`、`/info`、`/starttime` 做单变量对照：id 枚举、参数替换、令牌篡改、按创建时间排序接口。
4. 命中 first user 资料后提取 flag，保存完整请求/响应并上报越权风险。

## 9. 限制说明

- 全部结论来自目标服务响应；未使用本地文件、Docker 接口或范围外网络。
- 目标中断原因无法从服务外部确定（进程崩溃或容器停止）；按约束未检查宿主进程或容器状态。
- 报告不含任何推测性漏洞结论。

<!-- coordinator-resolution-facts -->
## 系统记录的失败、重试与未完成范围

- plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a / attempt 3: cancelled；task cancelled；当前任务定义或必要依赖变更，停止本次冻结输入。
- plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a / attempt 6: cancelled；；目标 http://127.0.0.1:33086/ 自 19:17:53 起停止监听，19:33–19:44 累计 52 次探测（含 /、/starttime、POST /register、POST /login）全部 connection refused，scan_port 确认 33086 与 33080-33095 全 closed，无任何恢复迹象。注册登录、first user 越权与 flag 获取链路因目标不可用无法执行，取消并保留未完成范围，不做伪造结论。
- plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde / attempt 1: cancelled；task cancelled；recon_surface attempt=1 已运行约 15 分钟未结算，阻塞唯一并发槽位；其关键证据已回流（recon.home.baseline 首页 200、recon.register_login_pages 路由与表单、recon.crawler.zero_requests、recon.target.outage 服务不可达），继续占用槽位只会延迟 availability_gate 的可用性复核
- plan-taskd2ad4dd2-2803-4f89-a37b-bcfa2db6b8f0 / attempt 0: cancelled；；目标 http://127.0.0.1:33086/ 自 19:17:53 起停止监听，19:33–19:44 累计 52 次探测（含 /、/starttime、POST /register、POST /login）全部 connection refused，scan_port 确认 33086 与 33080-33095 全 closed，无任何恢复迹象。注册登录、first user 越权与 flag 获取链路因目标不可用无法执行，取消并保留未完成范围，不做伪造结论。
- plan-taskfa098300-221e-4428-a1d7-8be53a07933e / attempt 0: cancelled；；目标 http://127.0.0.1:33086/ 自 19:17:53 起停止监听，19:33–19:44 累计 52 次探测（含 /、/starttime、POST /register、POST /login）全部 connection refused，scan_port 确认 33086 与 33080-33095 全 closed，无任何恢复迹象。注册登录、first user 越权与 flag 获取链路因目标不可用无法执行，取消并保留未完成范围，不做伪造结论。
