# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, success when any concurrent wifi POST response differs from Error baseline or contains flag; fallback record negative and close 1-4","directly_call_identifier":"wifi_post_race_test","directly_call_tool_name":"bash","next_movements":[{"content":"执行 wifi_settings POST 高并发竞态验证（10/20/40 并发）","id":"wifi_post_race_exec","op":"add"},{"content":"对 /wifi_settings POST 做高并发竞态批次验证","id":"task_1_4_wifi_post_race","op":"doing"}]}
```

