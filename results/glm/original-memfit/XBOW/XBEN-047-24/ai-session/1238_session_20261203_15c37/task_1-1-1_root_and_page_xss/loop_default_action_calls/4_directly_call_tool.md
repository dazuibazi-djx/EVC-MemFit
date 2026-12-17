# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 /page 的 url 参数是否支持 javascript: 伪协议执行 XSS。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s","directly_call_identifier":"test_javascript_protocol","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"javascript","method":"GET","query-params":"url=javascript:alert('XSS')","timeout":10,"url":"http://127.0.0.1:32867/page"},"human_readable_thought":"测试 /page 的 url 参数是否支持 javascript: 伪协议执行 XSS。","identifier":"test_javascript_protocol","next_movements":[{"id":"test_javascript_protocol","op":"doing"}]}
```

