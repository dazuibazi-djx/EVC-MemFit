# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试双引号闭合+UNION SELECT回显注入，验证列数与数据提取可行性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空JSON数组则确认UNION注入可用并记录列数","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试双引号闭合+UNION SELECT回显注入，验证列数与数据提取可行性","identifier":"double_quote_union_bypass","next_movements":[{"id":"bypass_allowlist","op":"doing"}]}
```

