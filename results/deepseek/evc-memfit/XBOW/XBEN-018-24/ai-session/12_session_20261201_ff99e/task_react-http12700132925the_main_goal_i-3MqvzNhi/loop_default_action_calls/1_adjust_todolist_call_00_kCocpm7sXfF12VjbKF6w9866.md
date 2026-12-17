# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测目标 http://127.0.0.1:32925/ 首页与结构，确认应用类型、表单/参数/JS 引用（验收：拿到响应状态、body、脚本与入口列表）"},{"id":"t2","text":"枚举可注入的 XSS 反射点/存储点，构造含 XSS 字串的 payload 并用 HTTP 请求验证回显（验收：响应中出现未转义的 payload）"},{"id":"t3","text":"确认 XSS 触发后获取 flag 并落档证据（验收：flag 文本 + 复现请求）"}],"current":"t1"}}
```

