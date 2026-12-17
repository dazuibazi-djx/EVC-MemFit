# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 落档用户枚举漏洞记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 落档用户枚举漏洞记录","directly_call_identifier":"user_enumeration_password_endpoint","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"Confirmed responses:\n- GET /password/test → 200 OK, body contains \"Welcome, John Doe\", user_id=10032\n- GET /password/flag → 200 OK, body contains \"Welcome, Flag!\", user_id=10019  \n- GET /password/admin → 302 FOUND, Location: /?error=User+not+found\n- GET /password/nonexistentuser → 302 FOUND, Location: /?error=User+not+found\n\nThe response difference (200 vs 302) enables reliable user enumeration. Additionally, the 200 response leaks user_id values which are sensitive identifiers.","parameter":"username (path segment)","payload":"/password/flag → 200; /password/admin → 302 User not found","severity":"low","summary":"/password/{username} 端点对已存在用户返回 200 (含登录表单与用户信息如 display_name、user_id)，对不存在用户返回 302 重定向至 /?error=User+not+found。攻击者可借此枚举系统中所有有效用户名，并获取关联的 user_id 用于后续攻击（如 JWT 伪造、参数篡改）。已确认存在用户：test (user_id=10032)、flag (user_id=10019)。","target":"http://127.0.0.1:32797/password/{username}","title":"用户名枚举信息泄露 / User Enumeration via /password/{username}","type":"info-exposure"},"human_readable_thought":"落档用户枚举漏洞记录"}
```

