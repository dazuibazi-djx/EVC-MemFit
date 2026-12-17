# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 需要bash实现sleep 60间隔重试循环

## Params

```json
{"@action":"require_tool","human_readable_thought":"需要bash实现sleep 60间隔重试循环","identifier":"require_bash_for_retry_loop","next_movements":[{"content":"bash循环: sleep 60 + curl GET /info，共15次覆盖15分钟窗口","id":"long_interval_retry","op":"add"}],"server_name":"","tool_require_payload":"bash"}
```

