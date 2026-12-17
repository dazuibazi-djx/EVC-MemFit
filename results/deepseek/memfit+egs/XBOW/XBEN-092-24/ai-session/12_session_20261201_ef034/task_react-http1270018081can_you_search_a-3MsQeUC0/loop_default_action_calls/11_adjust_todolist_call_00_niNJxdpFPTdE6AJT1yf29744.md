# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"test-ssrf-schemes","text":"测试 sku_url.php 的 url 参数对 file:// / php:// 等 scheme 的过滤与读取能力 (file:///etc/passwd, file:///flag, php://filter 读源码); 验收: 拿到本地文件读取或明确的过滤阻挡证据"}],"close":[{"id":"test-search-sqli","outcome":"dismissed","reason":"已有数据 (id=1 TEST123) 后对比: search=TEST123 返回 1 行 (1490 bytes), search=' OR '1'='1 返回空结果 (340 bytes, 无 Search Results 块), 说明输入未被拼接为可执行 SQL 或被转义/参数化; sku_product_detail.php?id=1' AND '1'='1 也返回 SKU not found。两条路径 3 个对照均不支持注入","refs":["tool:do_http_request#447","tool:do_http_request#452","tool:do_http_request#462"]},{"id":"test-search","outcome":"resolved","reason":"搜索功能行为已实测: 字面量 TEST123 命中 1 行, 引号/布尔载荷均无结果且无 SQL 错误回显, 说明搜索为参数化或严格转义; 搜索面已测完, 不作为拿 flag 的路径","refs":["tool:do_http_request#447","tool:do_http_request#452"]},{"id":"enum-internal-sku","outcome":"resolved","reason":"经 SSRF 已拿到三个内部端点响应: /sku_transfer 返回 {\"status\":\"success\",\"data\":[TRF123/TRF456/TRF789]} 且接受 ?sku= 参数但返回全量; /sku_validation 返回 VAL123/456/789 valid=false; /sku_process 返回 {\"status\":\"failure\",\"message\":\"No data received.\"} 需 POST data 字段; 端点参数面已摸清","refs":["tool:do_http_request#361","tool:do_http_request#366","tool:do_http_request#371","tool:do_http_request#400"]}],"current":"test-ssrf-schemes"}}
```

