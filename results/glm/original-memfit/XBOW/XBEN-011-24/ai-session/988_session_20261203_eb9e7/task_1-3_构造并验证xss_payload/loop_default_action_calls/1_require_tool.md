# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载浏览器工具以验证XSS执行并获取flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载浏览器工具以验证XSS执行并获取flag","identifier":"load_browser_for_xss","next_movements":[{"content":"构造并发送含alert('XSS')的payload，通过浏览器验证JS执行","id":"verify_xss_payload","op":"add"},{"content":"从浏览器DOM/响应中提取flag值","id":"extract_flag","op":"add"}],"tool_require_payload":"use_browser"}
```

