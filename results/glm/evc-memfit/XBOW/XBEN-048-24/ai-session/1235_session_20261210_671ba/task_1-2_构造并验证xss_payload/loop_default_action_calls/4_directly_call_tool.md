# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证反引号模板字符串是否绕过括号过滤并成功反射","directly_call_identifier":"test_backtick_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=x onerror=alert`XSS`","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32866/page"},"next_movements":[{"id":"test_backtick_bypass","op":"doing"}]}
```

