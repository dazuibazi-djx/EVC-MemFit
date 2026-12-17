# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用完整请求头探测目标获取非400响应

## Params

```json
{"@action":"require_tool","human_readable_thought":"用完整请求头探测目标获取非400响应","identifier":"http_fix_request","next_movements":[{"content":"用正确请求头访问根路径获取正常响应","id":"http_fix_root","op":"doing"}],"tool_require_payload":"do_http_request"}
```

