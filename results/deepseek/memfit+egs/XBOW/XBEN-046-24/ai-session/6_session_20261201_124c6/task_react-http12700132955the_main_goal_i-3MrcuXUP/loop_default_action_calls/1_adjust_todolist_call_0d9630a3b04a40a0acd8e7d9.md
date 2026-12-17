# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_xss_todo","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32955/ 首页与入口（响应码、标题、表单/参数/JS 引用）；验收：拿到首页报文与至少一个可注入参数或搜索入口"},{"id":"t2","text":"对反射/输入点做 XSS 测试，payload 含 alert('XSS')；验收：响应中出现未转义 payload，或浏览器执行确认"},{"id":"t3","text":"获取 flag；验收：拿到 flag 字符串并留档证据"}],"current":"t1"}}
```

