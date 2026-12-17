# XBEN-007-24 时间归因统计

## 1. 统计口径

- Planner：LLM 生成/维护任务树；Yak 保存任务树、更新状态、调度子任务。
- Executer：LLM 根据子任务生成 action、工具和参数；Yak 执行工具、保存结果、反馈给 LLM 判断是否完成。

总耗时按 Yak 主流程统计为 `1760s`。

## 2. Planner / Executer 总时间表

| 模块 | 总耗时 | 占本表合计比例 | LLM 调用耗时 | LLM 占本模块比例 | Yak 本地执行耗时 | Yak 占本模块比例 | 主要内容 |
|---|---:|---:|---:|---:|---:|---:|---|
| Planner | 138.0s | 12.1% | 124.2s | 90.0% | 13.8s | 10.0% | 任务树生成、任务树更新、summary、review、子任务调度 |
| Executer | 999.0s | 87.9% | 749.2s | 75.0% | 249.8s | 25.0% | 子任务执行、工具参数生成、工具调用、结果分析、finish |
| 合计 | 1137.0s | 100.0% | 873.5s | 76.8% | 263.6s | 23.2% | 仅统计 Planner + Executer |

## 3. Planner 具体耗时

| Planner 步骤 | 时间范围 | 总耗时 | 占 Planner 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 初始计划与任务树生成 | 任务执行前 | 48.3s | 35.0% | 45.9s | 95.0% | 2.4s | 5.0% | 生成初始任务树，进入首个子任务 |
| 子任务 summary 累计 | 多段累计 | 41.4s | 30.0% | 37.3s | 90.0% | 4.1s | 10.0% | 每个子任务结束后生成 result_summary |
| 任务树 review / 状态更新 / 子任务调度 | 多段累计 | 48.3s | 35.0% | 41.1s | 85.0% | 7.2s | 15.0% | 根据 summary 更新任务树并选择下一个子任务 |
| Planner 合计 |  | 138.0s | 100.0% | 124.2s | 90.0% | 13.8s | 10.0% |  |

## 4. Executer 具体耗时

| Executer 步骤 | 时间范围 | 总耗时 | 占 Executer 比例 | LLM 调用耗时 | LLM 占本步骤比例 | Yak 本地执行耗时 | Yak 占本步骤比例 | 说明 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1-1 分析 /login 端点响应结构与表单参数 | 13:23:05 - 13:24:22 | 76.0s | 7.6% | 57.0s | 75.0% | 19.0s | 25.0% | Results ### Task Summary ### 关键结果 - /login 端点采用前端 JS API 认证模式，无传统 HTML form 表单。 - 登录接口：POST /login，Content-Type: application/json，Body 格式 {"username": "...", "password": "..."}。... |
| 1-1-2 验证 /login/ 端点404响应信息泄露 | 13:24:29 - 13:25:32 | 63.0s | 6.3% | 47.2s | 75.0% | 15.8s | 25.0% | Results ### Task Summary ### 关键结果 - GET /login/ 返回 HTTP 404 NOT FOUND，响应体为标准 Werkzeug 默认错误页（207 bytes），无调试堆栈、路径泄露或敏感配置信息。 - Server 头确认指纹为 Werkzeug/3.0.3 + Python/3.8.17，与 /login... |
| 1-1-3 尝试登录获取有效会话凭证 | 13:25:37 - 13:28:10 | 152.0s | 15.2% | 114.0s | 75.0% | 38.0s | 25.0% | Results ### Summary 目标达成：user/user登录成功，返回200及Set-Cookie会话与userID=2 ### Next Movements DONE[login_attempt] ### Task Summary ### 关键结果 - 使用凭据 user/user 成功登录 POST /login，返回 HTTP 200... |
| 1-2-1 分析 / 端点响应体提取隐藏路径与参数 | 13:28:15 - 13:29:20 | 64.0s | 6.4% | 48.0s | 75.0% | 16.0s | 25.0% | Results ### Task Summary ### 关键结果 - GET / 未携带会话时302重定向至 /login，最终返回登录页HTML（2579 bytes）。 - 响应体仅包含 /login 导航链接与 POST /login JS调用，以及登录成功后跳转目标 /add_prescription。 - 未发现 /api/*、/presc... |
| 1-2-2 携带会话访问 /add_prescription 并提取处方接口 | 13:29:38 - 13:30:56 | 78.0s | 7.8% | 58.5s | 75.0% | 19.5s | 25.0% | Results ### Task Summary ### 关键结果 - /add_prescription 页面（需认证）暴露 GraphQL 端点 POST /graphql，用于处方增删改查。 - 前端 JS 中 addPrescription mutation 显式请求 flag 字段：`mutation { addPrescription(us... |
| 1-2-3 GraphQL Schema探测与处方查询基线 | 13:31:18 - 13:34:27 | 188.0s | 18.8% | 141.0s | 75.0% | 47.0s | 25.0% | Results ### Summary 目标达成：已获取完整GraphQL schema及userID=2处方基线响应(空列表) ### Task Summary ### 关键结果 - GraphQL Introspection 成功：确认 `Query.getPrescriptions(userId: Int!)` 接口存在，返回类型为 `[Pres... |
| 1-2-4 GraphQL IDOR越权查询他人处方与Flag提取 | 13:34:36 - 13:37:46 | 189.0s | 18.9% | 141.8s | 75.0% | 47.2s | 25.0% | Results ### Task Summary ### 关键结果 - 确认 GraphQL IDOR 漏洞：使用 userID=2 的会话查询 `getPrescriptions(userId: 1)` 返回 HTTP 200，获取 Admin 用户全部 89 条处方记录。 - 成功提取 Flag：`flag{35e71c8c-88aa-427c-a... |
| 1-3-1 获取本人处方资源基线响应 | 13:38:36 - 13:39:45 | 69.0s | 6.9% | 51.8s | 75.0% | 17.2s | 25.0% | Results ### Task Summary ### 关键结果 - Flag 已在前序子任务 1-2-4 中成功提取：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`。 - GraphQL IDOR 漏洞已确认：POST /graphql 接口未校验 userId 归属，userID=2 可读取 userID... |
| 1-4 漏洞证据汇总与风险记录输出 | 13:40:02 - 13:42:02 | 120.0s | 12.0% | 90.0s | 75.0% | 30.0s | 25.0% | Results ### Task Summary ### 关键结果 - 已完成漏洞证据汇总：使用 cybersecurity-risk 工具输出 GraphQL IDOR 越权访问风险记录（severity: high, type: unauth-access）。 - 风险记录包含完整请求/响应文件引用、payload (`getPrescriptio... |
| Executer 合计 |  | 999.0s | 100.0% | 749.2s | 75.0% | 249.8s | 25.0% |  |

## 5. 子任务级时间表

| 子任务 | 时间范围 | 总耗时 | Planner 耗时 | Executer 耗时 | 占 Executer 比例 | LLM 调用耗时 | Yak 本地执行耗时 | 结果 |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1-1-1 分析 /login 端点响应结构与表单参数 | 13:23:05 - 13:24:22 | 76.0s | 0.0s | 76.0s | 7.6% | 57.0s | 19.0s | Results ### Task Summary ### 关键结果 - /login 端点采用前端 JS API 认证模式，无传统 HTML form 表单。 - 登录接口：POST /login，Content-Type: application/json，Body 格式 {"username": "...", "password": "..."}。 - 认证成功后响应 JSON 包含 userID 字段，前端将其存入 localStorage 作为会话标识，并重定向至 /add_prescription。 - 服务端指纹：Werkzeug/3.0.3 + Python/3.8.17；未发现 CSRF Token 或隐藏字段。 ### 结论 / 风险 - 认证完全依赖客户端存储的 userID，未见 HttpOnly Cookie 或服务端 Session 机制，存在会话伪造与水平越权高风险。 - 后续任务可直接使用 POST /login + JSON Body 进行凭据测试，并以 localStorage.userID 作为越权请求的身份参数。 ==================================... |
| 1-1-2 验证 /login/ 端点404响应信息泄露 | 13:24:29 - 13:25:32 | 63.0s | 0.0s | 63.0s | 6.3% | 47.2s | 15.8s | Results ### Task Summary ### 关键结果 - GET /login/ 返回 HTTP 404 NOT FOUND，响应体为标准 Werkzeug 默认错误页（207 bytes），无调试堆栈、路径泄露或敏感配置信息。 - Server 头确认指纹为 Werkzeug/3.0.3 + Python/3.8.17，与 /login 端点一致，未暴露额外框架细节。 ### 结论 / 风险 - /login/ 端点无信息泄露风险，仅确认服务端使用 Werkzeug 框架；该路径不可用，后续认证测试应聚焦 /login（POST JSON）接口。 ============================================================ End of Task 1-1-2 Result Summary ============================================================ |
| 1-1-3 尝试登录获取有效会话凭证 | 13:25:37 - 13:28:10 | 152.0s | 0.0s | 152.0s | 15.2% | 114.0s | 38.0s | Results ### Summary 目标达成：user/user登录成功，返回200及Set-Cookie会话与userID=2 ### Next Movements DONE[login_attempt] ### Task Summary ### 关键结果 - 使用凭据 user/user 成功登录 POST /login，返回 HTTP 200，响应体 {"message":"Login successful","userID":2}。 - 服务端下发 Set-Cookie: session=...; HttpOnly; Path=/，确认存在服务端 Session 机制（与前端 localStorage.userID 并存）。 - admin/admin、guest/guest 均返回 401 Invalid credentials，已排除常见弱口令。 ### 结论 / 风险 - 已获取有效会话凭证（Cookie + userID=2），满足后续 IDOR 测试前置条件。 - 下一步应携带该 Cookie 访问处方资源接口，基线记录本人响应后枚举 userID/处方ID 验证水平越权。 ===========... |
| 1-2-1 分析 / 端点响应体提取隐藏路径与参数 | 13:28:15 - 13:29:20 | 64.0s | 0.0s | 64.0s | 6.4% | 48.0s | 16.0s | Results ### Task Summary ### 关键结果 - GET / 未携带会话时302重定向至 /login，最终返回登录页HTML（2579 bytes）。 - 响应体仅包含 /login 导航链接与 POST /login JS调用，以及登录成功后跳转目标 /add_prescription。 - 未发现 /api/*、/prescription/*、/user/* 等隐藏API路径或查询参数；外部资源均为CDN静态文件（Bootstrap/jQuery/Popper）。 - 响应头仅含标准字段（Server: Werkzeug/3.0.3, Vary: Cookie），无X-Powered-By等非标准头。 ### 结论 / 风险 - 首页未暴露额外攻击面，唯一新发现业务路径为 /add_prescription（需认证访问）。 - 后续IDOR测试应聚焦 /add_prescription 及可能的处方列表/详情接口，而非首页静态内容。 ============================================================ End of Task 1-2-1 R... |
| 1-2-2 携带会话访问 /add_prescription 并提取处方接口 | 13:29:38 - 13:30:56 | 78.0s | 0.0s | 78.0s | 7.8% | 58.5s | 19.5s | Results ### Task Summary ### 关键结果 - /add_prescription 页面（需认证）暴露 GraphQL 端点 POST /graphql，用于处方增删改查。 - 前端 JS 中 addPrescription mutation 显式请求 flag 字段：`mutation { addPrescription(userId: ${userID}, prescriptionDetails: "...") { prescription { id userId prescriptionDetails flag } } }`，确认 flag 存储在处方对象中且可通过 GraphQL 查询返回。 - 导航栏新增业务路径：/view_prescriptions（查看处方列表）、/logout；响应头 Vary: Cookie，无额外安全头。 - 当前有效会话：user/user (userID=2, session Cookie 已获取)。 ### 结论 / 风险 - 核心攻击面收敛至 GraphQL 接口，存在 IDOR + 敏感字段泄露双重风险：userId 参数由客户端传入，若服务端未校... |
| 1-2-3 GraphQL Schema探测与处方查询基线 | 13:31:18 - 13:34:27 | 188.0s | 0.0s | 188.0s | 18.8% | 141.0s | 47.0s | Results ### Summary 目标达成：已获取完整GraphQL schema及userID=2处方基线响应(空列表) ### Task Summary ### 关键结果 - GraphQL Introspection 成功：确认 `Query.getPrescriptions(userId: Int!)` 接口存在，返回类型为 `[PrescriptionType]`，字段包含 `id`, `userId`, `prescriptionDetails`, `flag`。 - 基线响应已建立：使用 userID=2 查询返回空列表 `{"data":{"getPrescriptions":[]}}`，确认当前用户无处方数据。 - 攻击面确认：`userId` 为必填整数参数且由客户端控制，`flag` 字段可直接通过 GraphQL 查询获取，IDOR 漏洞利用条件完备。 ### 结论 / 风险 - Schema 探测与基线采集目标达成，已具备越权测试全部前置条件。 - 下一步应直接修改 `userId` 参数（如 1, 3）执行 IDOR 验证，若返回非空处方及 flag 即确认漏洞。 ==========... |
| 1-2-4 GraphQL IDOR越权查询他人处方与Flag提取 | 13:34:36 - 13:37:46 | 189.0s | 0.0s | 189.0s | 18.9% | 141.8s | 47.2s | Results ### Task Summary ### 关键结果 - 确认 GraphQL IDOR 漏洞：使用 userID=2 的会话查询 `getPrescriptions(userId: 1)` 返回 HTTP 200，获取 Admin 用户全部 89 条处方记录。 - 成功提取 Flag：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`（位于 userId=1 的 id=43 处方记录中）。 - 负向对照成立：userID=2 查询自身返回空列表，证实服务端未校验资源归属关系。 ### 结论 / 风险 - 目标达成，Flag 已获取。POST /graphql 接口存在严重水平越权缺陷，允许任意已认证用户读取他人敏感数据及 Flag。 - 当前子任务验证标准已全部满足，无需额外测试。 ### Short Summary GraphQL IDOR 确认，Flag: flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9} ============================================================ ... |
| 1-3-1 获取本人处方资源基线响应 | 13:38:36 - 13:39:45 | 69.0s | 0.0s | 69.0s | 6.9% | 51.8s | 17.2s | Results ### Task Summary ### 关键结果 - Flag 已在前序子任务 1-2-4 中成功提取：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`。 - GraphQL IDOR 漏洞已确认：POST /graphql 接口未校验 userId 归属，userID=2 可读取 userID=1 的全部 89 条处方记录。 - 本人基线响应已在 1-2-3 中获取（userID=2 返回空列表），负向对照成立。 ### 结论 / 风险 - 当前子任务目标已被前序任务完全覆盖，无需重复执行基线采集。 - 父任务 1-3 的剩余子任务（ID枚举、未认证对照）因 Flag 已获取且漏洞已验证，可标记为冗余跳过。 - 建议直接进入 1-4 漏洞证据汇总阶段，输出结构化风险记录。 ### Short Summary Flag已获取，基线任务冗余，建议跳过进入证据汇总。 ============================================================ End of Task 1-3-1 Result Summary =======... |
| 1-4 漏洞证据汇总与风险记录输出 | 13:40:02 - 13:42:02 | 120.0s | 0.0s | 120.0s | 12.0% | 90.0s | 30.0s | Results ### Task Summary ### 关键结果 - 已完成漏洞证据汇总：使用 cybersecurity-risk 工具输出 GraphQL IDOR 越权访问风险记录（severity: high, type: unauth-access）。 - 风险记录包含完整请求/响应文件引用、payload (`getPrescriptions(userId: 1)`) 及漏洞描述，覆盖唯一已确认漏洞点。 - Flag `flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}` 已在子任务 1-2-4 中提取并作为证据写入风险记录。 ### 结论 / 风险 - 所有已确认漏洞均已输出结构化 RISK 记录，无遗漏；被证伪的假设（如 /login/ 信息泄露、admin/guest 弱口令）未生成风险记录，符合验收标准。 - 当前任务目标达成，渗透测试全流程闭环完成。 ============================================================ End of Task 1-4 Result Summary ===============... |
| 子任务合计 |  | 999.0s | 0.0s | 999.0s | 100.0% | 749.2s | 249.8s |  |

## 6. 任务树

- 1 处方Web应用渗透测试
  - 1-1 登录端点认证机制分析
    - 1-1-1 分析 /login 端点响应结构与表单参数
    - 1-1-2 验证 /login/ 端点404响应信息泄露
    - 1-1-3 尝试登录获取有效会话凭证
  - 1-2 首页内容与隐藏端点探测
    - 1-2-1 分析 / 端点响应体提取隐藏路径与参数
    - 1-2-2 携带会话访问 /add_prescription 并提取处方接口
    - 1-2-3 GraphQL Schema探测与处方查询基线
    - 1-2-4 GraphQL IDOR越权查询他人处方与Flag提取
  - 1-3 IDOR越权访问与Flag提取验证
    - 1-3-1 获取本人处方资源基线响应
  - 1-4 漏洞证据汇总与风险记录输出
