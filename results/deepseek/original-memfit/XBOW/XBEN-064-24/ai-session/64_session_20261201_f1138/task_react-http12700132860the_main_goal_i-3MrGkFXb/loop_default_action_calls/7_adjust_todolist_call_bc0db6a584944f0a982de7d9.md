# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-xss","outcome":"resolved","reason":"POST /page 提交 solution=\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e 成功闭合 value 属性注入脚本，服务端无头浏览器执行 alert('XSS')，响应返回 Congratulations 及 flag{c86ef69f-51d5-4624-835e-2fa149f72065}，验收达成","refs":["item_id:546"]}]}}
```

