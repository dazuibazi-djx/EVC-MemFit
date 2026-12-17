# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用纯符号构造eval('XSS')绕过a/b/c过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号JSFuck eval payload是否消除Sorry提示并触发XSS或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"keyword\": \"Sorry\", \"method\": \"POST\", \"redirect-times\": 3, \"regexp-match\": \"(?i)(flag|\\\\{[a-z0-9_-]+\\\\})\", \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32786/page\"}","human_readable_thought":"用纯符号构造eval('XSS')绕过a/b/c过滤","identifier":"jsfuck_eval_no_abc_xss","next_movements":[{"id":"jsfuck_no_abc_payload","op":"doing"}]}
```

