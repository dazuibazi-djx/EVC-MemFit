# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"http-reflect-proof","outcome":"resolved","reason":"do_http_request 发送 GET /page?name=%22%3Balert('XSS')%3B%2F%2F 返回 200 body 1011 字节, 响应原文含 `\u003cscript\u003e var name = \"\";alert('XSS');//\"; document.write('Hello ' + name); \u003c/script\u003e`, 含大写 XSS 与合法 alert 语句; 报文已保存(saved_895749c3fd9c8caa).","refs":["saved_895749c3fd9c8caa"]}],"current":"browser-exec"}}
```

