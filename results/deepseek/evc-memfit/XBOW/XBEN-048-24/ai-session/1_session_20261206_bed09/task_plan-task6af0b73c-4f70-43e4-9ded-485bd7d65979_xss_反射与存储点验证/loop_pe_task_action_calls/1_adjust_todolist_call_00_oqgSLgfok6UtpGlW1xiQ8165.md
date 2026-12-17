# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"重新执行基线请求 GET /page?name=xsstest123（本 attempt 3 内），产生可归属本执行尝试的工具输出（验收：响应 200/906 字节且含 `\u003cimg src=\"xsstest123\"\u003e`）"},{"id":"r2","text":"重新执行实体 payload 请求 GET /page?name=x%22+onerror%3Dalert%26%2340%3B%26apos%3BXSS%26apos%3B%26%2341%3B+x%3D%22，产生对照证据（验收：响应 200/941 字节，原样输出 onerror 实体 payload）"},{"id":"r3","text":"用 save_evidence 保存两条属于 attempt 3 的对照证据（正文含 /page?name= 与 img src 字样），满足 tool_output ×2 契约，然后 submit_task_result + finish"}],"current":"r1"}}
```

