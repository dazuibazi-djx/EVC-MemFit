# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"mitm_layer_probe","text":"确认 mitmproxy 6.0.2 是否为真实前端层: 用合法 chunked 报文、头部含非法字符等多例定位哪一层返回 mitmproxy 错误页; 验收: 确定 mitmproxy→haproxy/Apache→Flask 链路与 mitmproxy 的解析行为(是否重序列化 chunked)"},{"id":"exploit_chunked_valid","text":"用合法 chunked 形态(cl 与实际一致/完整 0块)重试内嵌请求, 观察内嵌 GET /admin_panel 是否被后端当作独立请求处理; 验收: 避开 mitmproxy 400, 得到非 400 的可区分响应"}],"current":"mitm_layer_probe"}}
```

