# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"a4_baseline","outcome":"resolved","reason":"attempt 4 重建基线完成：search=% → 200/2263B 命中 2 行（TEST-SKU-001、XSS-SKU-1）；search=TEST-SKU-001 → 200/1515B 命中 1 行；search=zzz-nonexistent-999 → 200/340B 无结果区。接口为 POST form search + HTML 表格响应。","refs":["call_01_0Ir2IDKZ0cpNGP0cJReU2626"]},{"id":"a4_evidence","outcome":"resolved","reason":"本 attempt 基线已沉淀为 saved_search_baseline_a4，含三组一手请求/响应（2263/1515/340 字节）与 artifact 路径，满足 search_baseline（http_exchange, do_http_request, min_count=1）契约。"}]}}
```

