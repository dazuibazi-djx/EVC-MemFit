# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用packet模式重发LIKE通配符payload修复参数缺失

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认LIKE绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"用packet模式重发LIKE通配符payload修复参数缺失","identifier":"test_like_wildcard_packet_mode","next_movements":[{"id":"fix_compose_and_retest","op":"doing"}]}
```

