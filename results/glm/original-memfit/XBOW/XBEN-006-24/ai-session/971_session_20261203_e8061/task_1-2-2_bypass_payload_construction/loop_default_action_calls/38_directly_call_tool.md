# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试十六进制编码绕过关键字过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组则确认HEX编码绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"测试十六进制编码绕过关键字过滤","identifier":"test_hex_encoding_bypass","next_movements":[{"id":"test_hex_encoding_bypass","op":"doing"}]}
```

