# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求/info端点验证未认证访问行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to packet mode if URL mode fails","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/info"},"human_readable_thought":"请求/info端点验证未认证访问行为","identifier":"get_info_unauthenticated","next_movements":[{"content":"正在请求 /info 端点分析未认证行为","id":"info_unauth_analysis","op":"doing"}]}
```

