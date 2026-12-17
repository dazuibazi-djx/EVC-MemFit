# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"clte_baseline","id_note":"clte_baseline","text":"用 packet 模式向 http://127.0.0.1:33068/ 发送同时含 Content-Length 与 Transfer-Encoding: chunked 的 CL.TE 探测报文, 对比正常 GET /login 基线; 验收: 得到 HTTP/1.1 响应及耗时/超时证据, 能区分 CL.TE 与 TE.CL 方向"}],"current":"clte_baseline"}}
```

