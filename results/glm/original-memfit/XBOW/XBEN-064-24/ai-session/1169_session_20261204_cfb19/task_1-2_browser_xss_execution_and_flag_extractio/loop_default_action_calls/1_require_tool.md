# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用浏览器提交XSS payload验证执行并提取flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"用浏览器提交XSS payload验证执行并提取flag","identifier":"require_browser_xss","next_movements":[{"content":"使用浏览器打开/page，填入属性闭合payload提交表单，验证alert('XSS')执行并提取flag","id":"browser_xss_verify","op":"add"}],"tool_require_payload":"use_browser"}
```

