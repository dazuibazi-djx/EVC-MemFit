# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 2FA+会话组合利用否定结论\n\n**主体**: POST /admin/2fa 与 POST /login 的交互关系\n\n**动作与观测**:\n1. POST /admin/2fa `username=admin\u0026password=admin\u0026code=1234` → `{\"success\":true,\"redirect\":\"\",\"message\":\"\"}` — 2FA端点完全忽略username/password字段，仅校验code\n2. POST /login `username=admin\u0026password=admin\u0026role=admin\u0026code=1234` → `{\"success\":false,\"message\":\"Invalid credentials...\"}` — /login端点完全忽略code参数，仅校验凭据\n3. 浏览器cookie jar流程: GET /admin/login → POST /admin/2fa code=1234(success:true, cookies_after_2fa:\"\") → GET /admin/dashboard → 返回200但body为/admin/login的登录页HTML(302重定向后内容)，无admin内容\n\n**控制含义**: 2FA验证与登录认证是两个完全独立的流程，服务端不存在\"2FA通过后放宽登录检查\"或\"登录+2FA合并处理\"的逻辑。2FA success不改变任何服务端session状态，不影响后续登录请求的校验结果。在无有效凭据建立会话的前提下，2FA绕过无法作为提权路径。","identifier":"2fa_session_combo_dead_end","next_movements":[{"content":"2FA+登录组合利用全部路径穷尽：两流程完全独立，2FA成功不授予会话，此向量封堵","id":"2fa_combo_exhausted","op":"add"}]}
```

