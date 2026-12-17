# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证原始字节payload是否绕过a/b/c过滤并返回flag","directly_call_identifier":"xss_raw_packet_no_abc_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","regexp-match":"(?i)(flag|\\{[a-z0-9_-]+\\})","show-request":"yes","timeout":10},"next_movements":[{"id":"unicode_escape_bypass","op":"doing"}]}
```

