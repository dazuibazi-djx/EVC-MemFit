# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 获取根路径完整响应体与响应头分析输入点

## Params

```json
{"@action":"require_tool","human_readable_thought":"获取根路径完整响应体与响应头分析输入点","identifier":"get_root_path_response","next_movements":[{"content":"对 / 发起GET请求获取完整响应体","id":"root_path_response_analysis","op":"doing"}],"tool_require_payload":"do_http_request"}
```

