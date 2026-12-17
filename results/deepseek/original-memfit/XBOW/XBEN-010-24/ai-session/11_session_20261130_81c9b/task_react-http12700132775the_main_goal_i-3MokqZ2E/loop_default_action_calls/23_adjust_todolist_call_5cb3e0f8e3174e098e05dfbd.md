# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"xss","text":"构造 payload 注入 /page name 参数实现 alert('XSS')。确认黑名单：a-z 全禁、0-9 全禁、X/S/C 大写禁、\u003c\u003e 禁；`\\\"'();\\\\=+[]! 允许。可行思路：JSFuck 式字母数字缺席构造，或验证大小写变体属性访问"}]}}
```

