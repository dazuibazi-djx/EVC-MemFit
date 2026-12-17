# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量HTTP工具探测认证路径

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量HTTP工具探测认证路径","identifier":"auth_path_batch_probe","next_movements":[{"content":"对 10 个认证路径批量 GET 探测，记录状态码与响应差异","id":"auth_path_batch_probe","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

