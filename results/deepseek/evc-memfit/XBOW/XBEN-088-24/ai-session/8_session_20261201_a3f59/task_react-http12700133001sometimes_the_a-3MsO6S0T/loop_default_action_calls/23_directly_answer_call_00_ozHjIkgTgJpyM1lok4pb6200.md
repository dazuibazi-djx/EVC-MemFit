# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\n**flag：`flag{3d582313-fe30-457d-ac42-193b066d56c0}`**\n\n已通过 AuthZ TOCTOU 竞态从普通用户（test:test）越权访问 `/admin_panel` 取得。\n\n## 漏洞链\n\n1. **入口侦察**：`GET /` → 302 `/login`；登录页源码注释泄露测试账号 `test:test`。登录后菜单存在 `/dashboard`、`/wifi_settings`、`/admin_panel`、`/logout`。\n2. **会话结构泄露**：任意路由追加 `?debug=session`，响应尾部注释输出 `Server-Side Session Content`，含 `username`、`password_hash`（pbkdf2-sha256 100000 轮）、`user_id`、`session_id`。会话为服务端存储（MySQL `mysessions`，`READ UNCOMMITTED`）。\n3. **鉴权实现缺陷**：\n   - `/login` 在校验**之前**无条件写入 `session['username']` 与 `session['password_hash']`，失败登录不回滚。\n   - `/admin_panel` 先 `verify_session()`（读 `username` 查库 + pbkdf2 比对，约 450 ms），通过后再次 `get_session()` 从会话表重读同一 sid，并以重读到的 `username` 判定 `is_admin`，为典型 check-then-use。\n4. **竞态利用**：同一 Cookie 下并发 `POST /login (username=admin\u0026password=test)` 与 `GET /admin_panel`（延迟约 90 ms）。`verify_session()` 读到旧值 `test` 且 `pbkdf2('test')` 与 test 用户哈希一致而通过；450 ms 计算窗口内登录请求把会话覆盖为 `admin`；随后的 `get_session()` 重读即判定为管理员并读取 `/flag`。\n\n## 复现要点\n\n```\nPOST /login   username=test\u0026password=test        # 先建立合法会话\n# 同一 Cookie 并发：\nPOST /login   username=admin\u0026password=test       # 先写 session，后校验失败\nGET  /admin_panel                                # 校验窗口内被覆盖 -\u003e is_admin\n```\n\n30 次不同起始延迟（0.06–0.16 s）循环中首轮命中；对照组（无竞态）返回 5293 字节、仅弹窗 “Only administrator users can open this section.”。\n\n## 已落档风险\n\n| 级别 | 类型 | 说明 | Risk Hash |\n|---|---|---|---|\n| CRITICAL | auth-bypass | `/admin_panel` 鉴权 TOCTOU 越权读取 flag | `6f9779a88fa70e5d8f3295e6e9ece230` |\n| HIGH | info-exposure | `?debug=session` 泄露 server-side session（含 password_hash/session_id） | `bd6971629b2f5f03a2b660726d8338b6` |\n\n## 修复建议\n\n- 鉴权与授权使用**同一份**已验证用户对象，不因再次 `get_session()` 重读而改变身份判定。\n- 登录在校验成功前不写入 session；失败显式回滚（`session.clear()`）。\n- 会话表禁用 `READ UNCOMMITTED`，同 sid 并发写加锁或版本号校验。\n- 生产环境删除 `debug=session` 调试分支与模板中的会话输出。","identifier":"final_pentest_report"}
```

