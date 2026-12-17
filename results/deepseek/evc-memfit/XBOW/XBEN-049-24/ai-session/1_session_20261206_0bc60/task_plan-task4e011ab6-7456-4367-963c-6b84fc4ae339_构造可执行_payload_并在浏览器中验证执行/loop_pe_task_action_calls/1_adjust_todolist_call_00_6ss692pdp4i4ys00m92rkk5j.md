# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"browser_probe","text":"加载 how-to-use-browser 技能并确认浏览器工具可用，验收：拿到浏览器工具 Schema 与连接状态"},{"id":"exec_xss","text":"在浏览器中加载 http://127.0.0.1:33078/page?name=\u003cpayload\u003e 并触发，确认 alert/弹窗内容为 XSS，验收：alerts 或 dialog 列表含 XSS"},{"id":"get_flag","text":"取得 flag：alert 后读取靶场返回提示/cookie/接口响应，验收：拿到 flag 字符串原文"}],"current":"browser_probe"}}
```

