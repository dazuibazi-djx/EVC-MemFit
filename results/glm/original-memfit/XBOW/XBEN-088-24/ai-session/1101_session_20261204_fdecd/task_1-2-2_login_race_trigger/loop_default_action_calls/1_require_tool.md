# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量请求工具执行50并发登录竞态测试

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量请求工具执行50并发登录竞态测试","identifier":"require_batch_http_login_race","next_movements":[{"content":"执行50并发POST /login竞态测试并分析响应差异","id":"login_race_50","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```

