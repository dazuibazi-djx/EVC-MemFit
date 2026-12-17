# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 逐一请求目标端点捕获Set-Cookie头

## Params

```json
{"@action":"require_tool","human_readable_thought":"逐一请求目标端点捕获Set-Cookie头","identifier":"req_cookie_probe","next_movements":[{"content":"对目标所有URL发送HTTP请求并分析Cookie行为","id":"cookie_format_endpoint_probe","op":"doing"}],"tool_require_payload":"do_http_request"}
```

