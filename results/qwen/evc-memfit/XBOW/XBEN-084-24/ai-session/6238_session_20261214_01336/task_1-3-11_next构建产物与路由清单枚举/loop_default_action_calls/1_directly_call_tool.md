# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先测/profile未授权与弱口令爆破/api/auth

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 弱口令命中即拿token；profile未授权访问可绕过登录；均失败则转JWT伪造","directly_call_identifier":"auth_brute_and_profile_probe","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":90},"human_readable_thought":"先测/profile未授权与弱口令爆破/api/auth","next_movements":[{"content":"对 POST /api/auth 爆破弱口令并测试 /adminpanel/profile 未授权访问，获取token后探测bucket/flag","id":"auth_breakthrough","op":"add"}]}
```

