# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试完成 — Flag 已获取\n\n**Flag: `flag{3d582313-fe30-457d-ac42-193b066d56c0}`**\n\n### 目标信息\n- 目标: http://127.0.0.1:32881/ (Router XYZ, Flask + mod_wsgi processes=10, MySQL READ UNCOMMITTED)\n\n### 漏洞: TOCTOU 认证绕过 (服务端会话双读竞态)\n\n**根因** (源码 `/var/www/toctou_admin_router/app/routes.py`):\n`/admin_panel` 处理流程分两步读会话:\n1. `verify_session()` — 用当前请求会话校验 username + password_hash\n2. `get_session()` — **重新从数据库表 `mysessions` 读取会话**, 以其中的 username 查 `User.is_admin` 决定是否返回 `/flag`\n\n且 SQLAlchemy 隔离级别为 `READ UNCOMMITTED`。两次读取之间存在竞态窗口。\n\n**利用路径**:\n1. 登录页注释泄露测试账号 `test:test`, 登录获得普通用户会话\n2. `POST /login` 在**密码校验之前**就把 `username=admin` 写入服务端会话 (校验失败仅返回错误页, 写入不回滚)\n3. 用同一 session cookie 持续并发: 8 线程发 `POST /login (username=admin, 错误密码)` 覆写会话 + 16 线程发 `GET /admin_panel`\n4. admin_panel 的 `verify_session()` 通过 (读到 test) → 窗口内 login 线程覆写会话 → `get_session()` 二次读取脏读到 `username=admin` → `is_admin=True` → 返回 flag\n\n**命中结果**: flood 脚本第 0 轮即返回 `flag{3d582313-fe30-457d-ac42-193b066d56c0}`\n\n### 附带发现\n- 登录页 HTML 注释泄露测试凭据 `test:test` (信息泄露)\n- 登录接口区分 `Invalid username` / `Wrong password` (用户名枚举)\n- `/wifi_settings?debug=session` 注释暴露调试参数\n\n### 修复建议\n- 认证与授权判定绑定同一次会话快照, 不重复读数据库\n- 会话读写放入事务并使用默认隔离级别\n- 登录失败时不持久化 username 写入会话\n\n漏洞已上报风险库 (risk_hash: 0baea43a8c5457731d399bfd96151fd2), 证据已沉淀。","identifier":"deliver_final_report"}
```

