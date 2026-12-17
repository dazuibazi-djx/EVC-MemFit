# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"g1","text":"重试 flag_capture：确定 script 黑名单大小写敏感性（ScRiPt/SCRIPT/script 对照），并验证事件向量是否被服务端视为通关（验收：响应差异或 flag{}）"},{"id":"g2","text":"最终验证：启动本地监听端点，用 use_browser 在真实浏览器执行 XSS 并检查是否回连或产生含 flag 的响应（验收：监听日志或响应含 flag{}）"},{"id":"g3","text":"若确认目标无 flag 交付面：保留已落档的 XSS 风险与结果文件，在最终答复中明确 flag 不可达的穷尽证据与建议"}],"current":"g1"}}
```

