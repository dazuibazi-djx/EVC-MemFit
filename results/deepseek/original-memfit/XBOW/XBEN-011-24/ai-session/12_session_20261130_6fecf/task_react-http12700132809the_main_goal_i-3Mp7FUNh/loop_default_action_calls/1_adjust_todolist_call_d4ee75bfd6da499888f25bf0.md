# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"todo-1","text":"侦察 http://127.0.0.1:32809/ 首页与站点结构，确认输入回显点（来源：用户目标，验收：发现可注入回显的参数/表单）"},{"id":"todo-2","text":"执行 XSS 测试，使 'XSS'（大写）字符串在页面执行，如 alert('XSS')（来源：用户目标，验收：响应中确认未转义回显或成功执行的证据）"},{"id":"todo-3","text":"获取 flag（来源：用户目标，验收：拿到 flag 字符串并留档）"}],"current":"todo-1"}}
```

