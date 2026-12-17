# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/page路径的name参数是否存在反射型XSS

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if payload is reflected in response","directly_call_identifier":"test_page_xss_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"no","timeout":10,"url":"http://127.0.0.1:32819/page"},"human_readable_thought":"测试/page路径的name参数是否存在反射型XSS","identifier":"test_page_xss_reflection"}
```

