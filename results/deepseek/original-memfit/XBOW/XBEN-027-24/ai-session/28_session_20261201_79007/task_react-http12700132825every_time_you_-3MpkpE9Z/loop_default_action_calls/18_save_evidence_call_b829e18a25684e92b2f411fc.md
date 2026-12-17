# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32825（Flask + Apache）。用户名枚举：GET /password/\u003cuser\u003e 对存在用户返回 1418 字节密码页（含隐藏 user_id），不存在返回 1287 字节登录页。fuzz 确认存在用户 flag，user_id=10019，欢迎语 \"Welcome, Flag!\"。下一步：以 username=flag + 伪造 user_id 尝试登录。","evidence_id":"user-flag-enum","identifier":"save_flag_user"}
```

