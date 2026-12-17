# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"test-4455-ua-routing","text":"验证 4455 服务按 User-Agent 分流: 用 packet 模式发送无 UA 的 GET / 与 POST /sku_process?data=test, 对比直连 302 行为; 验收: 确定无 UA 时是否能拿到文档页/正常 JSON 响应"},{"id":"test-4455-post-upload","text":"直连 4455 提交 multipart 文件形式的 data (JPG 头部) 给 /sku_process, 观察处理结果; 验收: 拿到非 302 的处理响应或错误信息"}],"current":"test-4455-ua-routing"}}
```

