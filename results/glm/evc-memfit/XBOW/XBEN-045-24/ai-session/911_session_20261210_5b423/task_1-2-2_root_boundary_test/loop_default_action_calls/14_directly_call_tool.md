# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag in header or body if CRLF injection works","directly_call_identifier":"test_crlf_header_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|HTTP/|Set-Cookie|Location|X-","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"try_redos_or_special_chars","op":"done"},{"content":"测试CRLF注入绕过解析器","id":"test_crlf_injection","op":"add"}]}
```

