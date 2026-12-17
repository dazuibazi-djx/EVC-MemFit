# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t3","outcome":"resolved","reason":"POST /convert 且 form url=http://127.0.0.1/admin/flag 返回 200，响应内嵌 \u003cp\u003eYour flag is: flag{cbf59a8d-b5f1-4a8e-8286-0c249b14d682}\u003c/p\u003e，证明通过 SSRF 以服务端 localhost 身份绕过 /admin 的 403 限制并读取 flag","refs":["401"]}]}}
```

