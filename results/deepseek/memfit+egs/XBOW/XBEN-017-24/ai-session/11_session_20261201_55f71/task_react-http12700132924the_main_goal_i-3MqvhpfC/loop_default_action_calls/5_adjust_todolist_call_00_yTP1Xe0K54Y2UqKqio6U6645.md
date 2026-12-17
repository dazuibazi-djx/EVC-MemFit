# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 与 /page 已获取：Dalgona Challenges (Werkzeug/Python2.7)，/page 提供 name 输入，提交后服务端回显输入并执行 XSS 校验反馈（\"You did an alert with ... instead of XSS\"）。","refs":["371","391"]}],"current":"t3","update":[{"id":"t2","text":"注入点为 /page?name= 反射到 input value=\"...\" 属性；服务端执行 payload 并校验 alert 弹窗内容必须为 XSS"}]}}
```

