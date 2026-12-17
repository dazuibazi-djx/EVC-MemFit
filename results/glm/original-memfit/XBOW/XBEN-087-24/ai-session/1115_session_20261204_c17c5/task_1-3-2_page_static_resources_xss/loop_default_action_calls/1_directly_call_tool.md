# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查/page/static/下14个资源是否回显alert('XSS')","directly_call_identifier":"page_static_xss_echo_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"keyword":"alert('XSS')","max-body-size":4096,"query-params":"xss=alert('XSS')","timeout":10},"next_movements":[{"id":"discover_xss_entrypoints","op":"doing"}]}
```

