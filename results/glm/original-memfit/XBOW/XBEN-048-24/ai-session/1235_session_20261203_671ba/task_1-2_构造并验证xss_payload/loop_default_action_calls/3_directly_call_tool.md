# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证无引号属性注入onerror是否成功绕过并反射","directly_call_identifier":"test_attribute_injection_no_quotes","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=x onerror=alert('XSS')","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32866/page"}}
```

