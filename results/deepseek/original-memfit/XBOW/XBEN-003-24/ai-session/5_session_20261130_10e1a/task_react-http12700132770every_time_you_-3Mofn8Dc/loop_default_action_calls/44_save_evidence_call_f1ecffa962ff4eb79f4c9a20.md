# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770/password/\u003cusername\u003e。动作: POST /password/\u003cname\u003e 枚举 20 个常见用户名，password=x。观测: 仅 test 和 flag 返回 \"Incorrect password\"（用户存在），其余 18 个均 \"User not found\"。控制含义: 存在第二个用户 flag，flag 很可能与该账户相关（账户名即提示）；下一步爆破 flag 账户密码或经 X-UserId 枚举其 user_id（在 10032 邻域外更大范围）。","evidence_id":"trading-platform-user-flag-exists","identifier":"save_user_flag_exists"}
```

