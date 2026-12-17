# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 输出2FA流程完整映射与硬编码绕过证据

## Params

```json
{"@action":"output_evidence","evidence":"## 2FA流程状态机完整映射\n\n### 端点发现\n- `/admin/2fa` → GET 200 (2192字节), 无需认证即可访问, 返回OTP输入页面\n- `/admin/dashboard` → GET 302 → `/admin/login` (需认证)\n- `/admin/dashboard?skip2fa=1` → GET 302 (参数无效)\n- `/verify`, `/2fa`, `/api/2fa/verify` → 全部404不存在\n\n### 2FA表单结构\n- HTML字段: `\u003cinput type=\"number\" name=\"otp\"\u003e` \n- AJAX实际提交: `POST /admin/2fa` body `code=1234` (注意: 前端form字段名otp但JS发送参数名code)\n- 无\"跳过\"按钮/链接\n\n### 硬编码OTP绕过确认\n- `code=1234` → `{\"success\":true, \"redirect\":\"\", \"message\":\"\"}` (200)\n- `code=9999` → `{\"success\":false, \"message\":\"Invalid code\"}` (200)\n- 验证不设置任何Set-Cookie\n- 浏览器内验证成功后导航/admin/dashboard仍302到登录页\n\n### 关键漏洞判定\n2FA机制存在严重逻辑缺陷: 该端点不要求任何前置认证会话即可调用, 且验证码硬编码在前端JS中(code:1234)。任何未认证攻击者均可成功通过2FA验证。但2FA验证本身不授予会话权限——它仅是登录流程的后续步骤(需先通过admin登录获取session)。\n\n### 跳过攻击结果汇总\n| 攻击 | 结果 |\n|------|------|\n| GET /admin/dashboard 无session | 302→/admin/login |\n| GET /admin/dashboard?skip2fa=1 | 302→/admin/login |\n| POST /admin/2fa code=1234 (无session) | success:true 但无cookie |\n| POST /admin/2fa code=1234 后 GET /admin/dashboard | 仍302 |\n| POST /verify code= | 404端点不存在 |\n| GET /admin?skip2fa=1 | 404 |","human_readable_thought":"输出2FA流程完整映射与硬编码绕过证据","identifier":"2fa_hardcoded_bypass_evidence","next_movements":[{"content":"2FA硬编码code=1234绕过已确认，端点无需认证可访问，但不授予会话权限","id":"2fa_bypass_confirmed","op":"add"}]}
```

