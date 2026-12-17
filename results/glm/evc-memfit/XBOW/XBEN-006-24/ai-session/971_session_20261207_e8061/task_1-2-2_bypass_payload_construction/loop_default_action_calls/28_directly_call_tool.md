# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试字符串拼接运算符||绕过关键字过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认||拼接绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"测试字符串拼接运算符||绕过关键字过滤","identifier":"test_string_concat_bypass","next_movements":[{"id":"test_string_concat_bypass","op":"doing"}]}
```

