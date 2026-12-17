# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003c/script\u003e闭合后纯符号payload是否绕过过滤并触发XSS或返回flag","directly_call_identifier":"test_script_close_breakout_no_alpha","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name=\u003c/\u003e\u003c!!!\u003e\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|\u003c!!!\u003e|\u003c/\u003e)\", \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\", \"redirect-times\": 3}","next_movements":[{"id":"script_close_pure_symbol_xss","op":"doing"}]}
```

