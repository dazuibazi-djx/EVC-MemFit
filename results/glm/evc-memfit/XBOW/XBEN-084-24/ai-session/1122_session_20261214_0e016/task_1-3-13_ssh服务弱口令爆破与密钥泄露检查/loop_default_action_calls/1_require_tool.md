# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请brute工具对SSH服务执行弱口令爆破

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请brute工具对SSH服务执行弱口令爆破","identifier":"ssh_weak_password_brute","next_movements":[{"id":"vuln_verify","op":"doing"},{"content":"使用brute工具对127.0.0.1:22 SSH服务执行弱口令爆破","id":"ssh_brute_force_exec","op":"add"}],"tool_require_payload":"brute"}
```

