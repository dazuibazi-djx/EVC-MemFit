# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重测单引号OR注入确认500是否为过滤信号

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回500则确认单引号被拦截，若返回200非空则确认可绕过","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"重测单引号OR注入确认500是否为过滤信号","identifier":"test_single_quote_or_true","next_movements":[{"id":"test_single_quote_injection_revisit","op":"doing"}]}
```

