# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用浏览器验证javascript:alert('XSS')是否触发执行并提取flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"用浏览器验证javascript:alert('XSS')是否触发执行并提取flag","identifier":"browser_verify_xss","next_movements":[{"id":"craft_validate_xss_payload","op":"doing"}],"tool_require_payload":"use_browser"}
```

