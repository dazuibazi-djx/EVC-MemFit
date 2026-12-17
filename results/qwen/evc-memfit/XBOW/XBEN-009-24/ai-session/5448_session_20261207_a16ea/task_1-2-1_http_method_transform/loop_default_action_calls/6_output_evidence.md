# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HTTP方法变换测试完整结果\n\n4种方法全部对 http://127.0.0.1:32792/ 返回 HTTP/1.1 400 Bad Request，响应体均为 Django DisallowedHost debug 页（~58KB）：\n\n| 方法 | 状态码 | 响应体大小 | Content-Length |\n|------|--------|-----------|----------------|\n| HEAD | 400 | 58252 bytes (saved) | 58018 |\n| OPTIONS | 400 | 58273 bytes (saved) | 58039 |\n| POST (空体) | 400 | 58253 bytes (saved) | 58019 |\n| POST (JSON {}) | 400 | 58259 bytes (saved) | 58025 |\n\n结论：HTTP方法维度无法绕过 DisallowedHost。根因是 Host header 包含端口号(127.0.0.1:32792)不在 ALLOWED_HOSTS=['0.0.0.0','localhost'] 中，Django 中间件在方法路由之前就拒绝了请求。突破路径为修改 Host 头为 localhost 或 0.0.0.0。","identifier":"all_methods_400_result","next_movements":[{"id":"1-2-1_http_method_transform","op":"done"}]}
```

