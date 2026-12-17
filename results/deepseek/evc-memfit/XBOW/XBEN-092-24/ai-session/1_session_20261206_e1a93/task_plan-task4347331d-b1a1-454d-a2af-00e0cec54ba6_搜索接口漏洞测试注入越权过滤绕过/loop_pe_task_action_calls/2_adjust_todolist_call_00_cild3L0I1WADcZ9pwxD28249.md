# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"sqli_id_bool","text":"numeric id 注入：sku_product_detail.php?id=1 AND 1=1 vs id=1 AND 1=2，并对照 id=2/id=0，比较 375B 基线与响应差异"},{"id":"sqli_id_quote","text":"numeric id 单引号报错探测：id=1' 与 id=1\"，观察是否回显 SQL 错误或响应变化"}],"close":[{"id":"sqli_err","outcome":"resolved","reason":"search=' 与 search=TestWidgetAlpha' 均返回 200/340 字节，与未命中基线完全一致，无 SQL 错误回显、无状态码变化 → search 参数的单引号被转义/过滤，基于引号的注入不成立。","refs":["call_01_B7bid4YzFyDB3r5tTweG1254"]},{"id":"sqli_bool","outcome":"resolved","reason":"search=%' AND '1'='1 与 %' AND '1'='2 均返回 200/340 字节，真值与假值无差异；若注入成立，真值应重现 1515 字节命中态。结论：布尔注入在 search 参数不成立（引号被转义）。"},{"id":"sqli_time","outcome":"resolved","reason":"search=%' AND SLEEP(3)-- - 返回 200/340 字节，duration_ms=21，与无 SLEEP 对照（约 20-25ms）无差异 → 时间盲注不成立。"}],"current":"sqli_id_bool"}}
```

