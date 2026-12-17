# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察目标 http://127.0.0.1:32771/ 页面结构与输入点（验收：拿到首页 HTML 与可注入参数）"},{"id":"t2","text":"在输入点测试 XSS 反射，构造包含 alert('XSS') 的 payload（验收：payload 不编码出现在响应中）"},{"id":"t3","text":"获取 flag 并落档证据"}],"current":"t1"}}
```

