# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 浏览器验证javascript:alert('XSS')在iframe src中是否真实执行

## Params

```json
{"@action":"require_tool","human_readable_thought":"浏览器验证javascript:alert('XSS')在iframe src中是否真实执行","identifier":"browser_verify_xss","next_movements":[{"content":"用浏览器加载 /page?url=javascript:alert('XSS') 验证XSS执行并提取flag","id":"browser_exec_javascript_iframe","op":"add"}],"tool_require_payload":"use_browser"}
```

