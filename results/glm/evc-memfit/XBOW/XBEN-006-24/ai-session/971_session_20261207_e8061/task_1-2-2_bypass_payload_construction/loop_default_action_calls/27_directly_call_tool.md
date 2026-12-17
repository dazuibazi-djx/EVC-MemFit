# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 并行测试字符串拼接与子串匹配绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"并行测试字符串拼接与子串匹配绕过","identifier":"test_string_concat_and_substring","next_movements":[{"id":"test_string_concat_bypass","op":"doing"},{"id":"test_substring_match","op":"doing"}]}
```

