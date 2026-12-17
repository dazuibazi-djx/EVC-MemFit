# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号payload是否通过document.write二次解析触发XSS或返回flag","directly_call_identifier":"test_document_write_xss_primitive","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name='+'XSS'+'\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|XSS)\", \"show-request\": \"yes\", \"timeout\": 10, \"redirect-times\": 3}","identifier":"test_document_write_xss_primitive","next_movements":[{"id":"test_non_tag_xss_primitive","op":"doing"}]}
```

