# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 请求/source获取完整源码

## Params

```json
{"@action":"require_tool","human_readable_thought":"请求/source获取完整源码","identifier":"fetch_source_code","next_movements":[{"content":"对 /source 发起 GET 请求获取完整响应体","id":"fetch_source_endpoint","op":"add"}],"tool_require_payload":"do_http_request"}
```

