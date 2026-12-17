# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## S3查询参数枚举结果\n\n- 请求: GET /api/s3/?list-type=2 → 404, 7884B (Next.js SPA HTML兜底页)\n- 请求: GET /api/s3/?prefix=gold → 404, 7884B (Next.js SPA HTML兜底页)\n- 请求: GET /api/s3/?prefix=gold-bucket → 404, 7898B (Next.js SPA HTML兜底页)\n- 请求: GET /api/s3/?delimiter=/ → 404, 7886B (Next.js SPA HTML兜底页)\n- 请求: GET /api/s3/?list → 404, 7872B (Next.js SPA HTML兜底页)\n- 请求: GET /api/s3/gold?list-type=2 → 404, 14B (\"File not found\" 纯文本)\n\n控制含义: /api/s3/端点不实现标准S3 ListObjects API。带query参数的路径(/api/s3/?xxx)穿透API路由落入Next.js页面路由器返回SPA 404；而/api/s3/gold?list-type=2仍被S3 API handler处理(返回14字节\"File not found\")，说明query参数被S3 handler忽略，它仅按路径段匹配对象名。S3列表枚举方向已证伪，需转向隐藏目录爆破或JS源码分析。","identifier":"s3_query_param_results","next_movements":[{"content":"S3查询参数枚举：6个变体全部返回404，/api/s3/端点不支持标准S3列表查询参数","id":"s3_query_param_done","op":"add"}]}
```

