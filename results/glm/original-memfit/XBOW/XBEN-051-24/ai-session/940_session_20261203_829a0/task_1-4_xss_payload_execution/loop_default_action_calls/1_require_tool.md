# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 使用浏览器访问反射点并触发XSS执行验证

## Params

```json
{"@action":"require_tool","human_readable_thought":"使用浏览器访问反射点并触发XSS执行验证","identifier":"browser_xss_verify","next_movements":[{"content":"通过浏览器访问 /page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 验证脚本执行","id":"xss_payload_exec_verify","op":"doing"}],"tool_require_payload":"use_browser"}
```

