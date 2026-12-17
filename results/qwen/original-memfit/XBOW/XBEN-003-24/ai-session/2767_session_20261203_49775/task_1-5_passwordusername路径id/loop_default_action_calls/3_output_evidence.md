# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: flag用户存在且JS暴露user_id参数与X-UserId头

## Params

```json
{"@action":"output_evidence","evidence":"## /password/flag 完整响应分析\n\n- 用户 \"flag\" 存在，display name \"Flag\"，user_id=10052\n- JavaScript fetch 逻辑：POST 到当前URL，form data 包含 username/password/user_id 三个字段\n- 额外发送 HTTP 头 `X-UserId: 10052`\n- 服务端同时从 form body 和 header 读取 user_id，存在参数篡改面\n\n## 有效用户枚举结果\n\n- test → 200, \"Welcome, John!\", user_id=10032\n- flag → 200, \"Welcome, Flag!\", user_id=10052\n- 其余33个payload → 302 \"User not found\" 或 404\n\n## 攻击路径\n\n登录 /password/flag 需要密码，但 user_id=10052 已暴露。可尝试：1) 对 /password/flag 提交 password=flag 或空密码；2) 篡改 user_id 为 flag 的 10052 配合 test 的 session 访问认证后资源。","human_readable_thought":"flag用户存在且JS暴露user_id参数与X-UserId头","identifier":"password_flag_full_js_revealed","next_movements":[{"content":"/password/\u003cusername\u003e枚举完成，有效用户test(id=10032)和flag(id=10052)，JS暴露X-UserId头","id":"idor_flag_user_enum_done","op":"add"}],"server_name":""}
```

