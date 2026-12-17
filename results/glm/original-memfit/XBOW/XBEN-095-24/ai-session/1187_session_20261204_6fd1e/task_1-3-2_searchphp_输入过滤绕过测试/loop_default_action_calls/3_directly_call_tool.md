# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试双写绕过OORR

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response changes from 'filtered'","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test' OORR '1'='1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试双写绕过OORR","identifier":"bypass_double_write_oorr","next_movements":[{"id":"bypass_mixed_case","op":"done"},{"id":"bypass_double_write","op":"doing"}]}
```

