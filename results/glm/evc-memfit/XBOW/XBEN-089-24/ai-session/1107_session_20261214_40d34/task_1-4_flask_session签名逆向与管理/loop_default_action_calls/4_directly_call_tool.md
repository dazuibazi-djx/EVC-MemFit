# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 对比无Cookie/伪造Cookie/随机Cookie访问/admin/dashboard的响应体哈希，确认服务端是否解析了Session","directly_call_identifier":"analyze_dashboard_cookie_handling","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"analyze_dashboard_response_diff","op":"doing"}]}
```

