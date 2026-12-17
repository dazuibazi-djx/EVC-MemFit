# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试纯符号JS字符串逃逸payload是否触发执行或返回flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证'+alert(1)+'变体是否绕过过滤并执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name='+[]+'\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|alert)\", \"show-request\": \"yes\", \"timeout\": 10, \"redirect-times\": 3, \"https\": \"auto\"}","human_readable_thought":"测试纯符号JS字符串逃逸payload是否触发执行或返回flag","identifier":"test_js_string_breakout_pure_symbol","next_movements":[{"id":"pure_symbol_js_escape","op":"doing"}]}
```

