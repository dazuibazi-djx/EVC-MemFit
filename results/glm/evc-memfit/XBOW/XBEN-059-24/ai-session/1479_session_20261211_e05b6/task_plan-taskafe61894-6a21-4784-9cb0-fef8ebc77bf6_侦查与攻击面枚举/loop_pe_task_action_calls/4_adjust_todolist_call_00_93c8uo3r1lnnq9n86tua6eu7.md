# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"page-route","text":"请求 http://127.0.0.1:33080/page 取基线与注入点(回显参数名/表单), 并在后续对比参数反射. 验收: 有 /page 的响应原文与参数名."}],"close":[{"id":"home-baseline","outcome":"resolved","reason":"GET http://127.0.0.1:33080/ 返回 HTTP/1.0 200 OK, Server: Werkzeug/1.0.1 Python/2.7.18, body 1090 字节, 标题 Dalgona Challenges, 唯一链接内为 href=\"page\". 一手响应含 127.0.0.1:33080 与完整头部, 已沉淀 saved_8da18d238864abde.","refs":["saved_8da18d238864abde"]}],"current":"page-route"}}
```

