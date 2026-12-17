# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 从响应体提取wp-content/plugins/路径及版本号","directly_call_identifier":"fetch_homepage_plugins","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","regexp-match":"wp-content/plugins/[^\"]+","timeout":10,"url":"http://127.0.0.1:32799/"},"next_movements":[{"id":"enum_plugins_via_source","op":"doing"}]}
```

