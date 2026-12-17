# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 /page/ 路径的 url 参数是否存在相同的 XSS 反射。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s","directly_call_identifier":"test_page_trailing_slash_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"javascript","query-params":"url=javascript:alert('XSS')","timeout":10,"url":"http://127.0.0.1:32867/page/"},"human_readable_thought":"测试 /page/ 路径的 url 参数是否存在相同的 XSS 反射。","next_movements":[{"id":"test_quote_escape_payload","op":"done"},{"id":"test_page_trailing_slash","op":"doing"}]}
```

