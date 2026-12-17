# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/page页面name参数的XSS反射情况。

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32868/page"},"human_readable_thought":"测试/page页面name参数的XSS反射情况。","identifier":"test_page_name_param_xss","next_movements":[]}
```

