# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 打开/page并注入name变量验证DOM XSS触发

## Params

```json
{"@action":"require_tool","human_readable_thought":"打开/page并注入name变量验证DOM XSS触发","identifier":"browser_dom_xss_verify","next_movements":[{"content":"使用浏览器打开/page并通过JS注入name变量触发document.write执行XSS","id":"page_dom_xss_browser","op":"doing"}],"tool_require_payload":"use_browser"}
```

