# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 /page 的 url 参数是否存在反射型 XSS。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s","directly_call_identifier":"test_page_url_param_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\u003cscript\u003e","query-params":"url=\u003cscript\u003ealert('XSS')\u003c/script\u003e","timeout":10,"url":"http://127.0.0.1:32867/page"},"human_readable_thought":"测试 /page 的 url 参数是否存在反射型 XSS。","identifier":"test_page_url_param_xss","next_movements":[]}
```

