# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用session访问step2观察SSTI回显

## Params

```json
{"@action":"require_tool","human_readable_thought":"用session访问step2观察SSTI回显","identifier":"require_http_for_step2","next_movements":[{"content":"使用sessionid=4t0xp5bpnks4bdtoznons9ghl02qmla1访问/accounts/register/step2/，观察name字段{{7*7}}是否被渲染为49，确认SSTI注入点","id":"access_step2_with_session","op":"doing"}],"tool_require_payload":"do_http_request"}
```

