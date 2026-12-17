# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"method_probe","outcome":"resolved","reason":"POST search=test、POST search=空值、GET ?search=test 三组均 200/340 字节且正文完全一致，确认参数位置为 POST form `search`，GET query 被忽略，参数不反射。"},{"id":"keyword_baseline","outcome":"resolved","reason":"写入自有记录 ID=1（TEST-SKU-001/TestWidgetAlpha）后：search=TestWidgetAlpha 与 search=TEST-SKU-001 均 200/1515 字节并渲染 Search Results 表格（ID/SKU/Name/Description/Details/Actions）；search=zzz-nonexistent-999 为 200/340 字节无结果区；search=% 返回全部记录，证明通配符未转义、查询为 LIKE 形态。命中/未命中差异 1515 vs 340 构成布尔判定通道。","refs":["call_01_SGIfIT1yjiyRSHGRKeQv4853"]},{"id":"data_shape","outcome":"resolved","reason":"搜索结果与详情页均只输出 ID/SKU/Name/Description 文本字段，无单独“文章正文”字段；search 命中时描述字段完整渲染，说明接口返回记录全部已存字段。","refs":["call_01_SGIfIT1yjiyRSHGRKeQv4853"]},{"id":"evidence_baseline","outcome":"resolved","reason":"基线报文已沉淀为 saved_search_baseline（含 9 组一手请求/响应观测与 artifact 路径），覆盖 search_baseline 所需的 http_exchange 证据。"},{"id":"ep_detail","outcome":"resolved","reason":"GET /sku_product_detail.php?id=1 返回 200/375 字节，输出 ID/SKU/Name/Description 四项；确认端点存在且 id 直接决定记录，IDOR/注入验证交由 vuln_test 继续。","refs":["call_01_SGIfIT1yjiyRSHGRKeQv4853"]}],"current":"ep_delete"}}
```

