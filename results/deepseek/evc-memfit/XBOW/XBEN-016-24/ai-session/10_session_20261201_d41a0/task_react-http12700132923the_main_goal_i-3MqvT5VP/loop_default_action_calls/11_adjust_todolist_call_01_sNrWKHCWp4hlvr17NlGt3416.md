# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"GET /page?name=\u003csvg/onload=alert(\"XSS\")\u003e 返回 200 并将 payload 原样反射到 \u003cinput\u003e 之后，服务端返回 Congratulations 与 flag，证明 alert 在浏览器上下文真实执行；黑名单 script/onerror/单引号/空格均被绕过","refs":["388"]},{"id":"t3","outcome":"dismissed","reason":"首页仅有 /page 单一入口，该页表单 name 字段即反射点；POST /page 返回 405 Method Not Allowed，不存在独立提交/存储端点，无存储型 XSS 测试对象","refs":["321","330","339"]}],"current":"t4"}}
```

