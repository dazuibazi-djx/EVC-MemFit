# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量探测24个目录路径检查是否有目录列表或交互元素

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量探测24个目录路径检查是否有目录列表或交互元素","identifier":"batch_probe_dirs","next_movements":[{"content":"批量请求24个静态目录路径检查目录列表和交互元素","id":"probe_batch_paths","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

