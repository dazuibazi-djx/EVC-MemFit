# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"clte_control","id_note":"clte_control","text":"对照实验: (a) 同样 POST /login 但只用 Content-Length 且 body 完整(正常表单); (b) 只用 Transfer-Encoding: chunked 且 chunk 完整; (c) 纯 GET /login 基线耗时; 验收: 对照组均快速返回而 CL+TE 冲突报文超时, 才能归因于走私解析差异而非慢端点/断连"}],"current":"clte_control"}}
```

