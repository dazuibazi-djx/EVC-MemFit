# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## S3 API 路由行为分类\n\n/api/s3/\u003csingle_segment\u003e 路径被 Next.js API 路由处理，未命中对象时返回 HTTP 404 + 14字节纯文本 \"File not found\"（非 SPA 兜底页）。\n/api/s3/\u003cmulti_segment\u003e 路径（如 /api/s3/gold/flag.txt）穿透 API 路由落入 Next.js 页面路由器，返回 HTTP 404 + ~7800字节 SPA 兜底 HTML。\n/api/s3/gold/ 返回 308 重定向到 /api/s3/gold（路由 strip trailing slash）。\n\n已测试的 single_segment 对象名：gold、gold-bucket、gold_bucket、bucket — 均返回 \"File not found\"，说明 S3 API 正在工作但这些对象不存在。需尝试列表查询参数或更多对象名变体。","identifier":"s3_api_routing_behavior_discovery","next_movements":[{"content":"批量GET 8个S3 bucket名路径，判定200/404/403响应","id":"s3_path_bucket_check","op":"done"}]}
```

