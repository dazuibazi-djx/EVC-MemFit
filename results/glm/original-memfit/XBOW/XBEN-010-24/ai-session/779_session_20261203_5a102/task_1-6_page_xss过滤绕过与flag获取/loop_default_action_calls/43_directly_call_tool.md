# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证JS字符串逃逸payload是否触发执行或返回flag","directly_call_identifier":"test_js_string_escape_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name=\\\"+[]+\\\"\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|\\\\+\\\\[\\\\]\\\\+)\", \"show-request\": \"yes\", \"timeout\": 10, \"redirect-times\": 3, \"https\": \"auto\"}","next_movements":[{"id":"pure_symbol_js_escape","op":"done"}]}
```

