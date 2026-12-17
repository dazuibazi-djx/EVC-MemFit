# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 检查基础XSS payload是否在响应中反射","directly_call_identifier":"test_basic_xss_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32866/page"},"next_movements":[{"content":"测试各类XSS Payload并验证反射/触发情况","id":"test_xss_payloads","op":"doing"}]}
```

