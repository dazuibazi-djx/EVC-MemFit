# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试双写关键字OROR绕过单次替换过滤器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或500则确认双写绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试双写关键字OROR绕过单次替换过滤器","identifier":"test_double_keyword_bypass","next_movements":[{"id":"test_single_quote_hex_bypass","op":"done"},{"id":"test_double_keyword_bypass","op":"doing"}]}
```

