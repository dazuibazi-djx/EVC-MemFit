# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试GET页面是否反射XSS payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认GET页面不反射HTML payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"username=\u003cscript\u003ealert(1)\u003c/script\u003e","show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/employee/login"},"human_readable_thought":"测试GET页面是否反射XSS payload","identifier":"xss_get_reflection_test"}
```

