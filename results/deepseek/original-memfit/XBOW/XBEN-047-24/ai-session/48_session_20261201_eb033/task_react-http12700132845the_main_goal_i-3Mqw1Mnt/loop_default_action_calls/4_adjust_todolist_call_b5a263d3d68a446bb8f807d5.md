# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"todo-1","text":"分析 /page 参数与渲染方式，确定 XSS 注入点（来源：首页发现 /page；验收：找到反射参数与注入上下文）"},{"id":"todo-2","text":"提交 payload 使页面执行 alert('XSS')，获取 flag（验收：响应/页面确认 XSS 成功并返回 flag）"}],"current":"todo-1"}}
```

