# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"search_hit_name","params":{"form":{"search":"TestWidgetAlpha"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"搜索已存在的 name 值，观察命中时渲染格式与字段","tool_name":"do_http_request"},{"identifier":"search_hit_sku","params":{"form":{"search":"TEST-SKU-001"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"搜索已存在的 SKU 编码，确认可匹配字段","tool_name":"do_http_request"},{"identifier":"search_miss","params":{"form":{"search":"zzz-nonexistent-999"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"未命中关键词作阴性对照，区分命中/未命中输出","tool_name":"do_http_request"},{"identifier":"search_wildcard","params":{"form":{"search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"通配符 % 对照，探测是否直接拼接进 LIKE 查询","tool_name":"do_http_request"},{"identifier":"get_product_detail","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_product_detail.php?id=1"},"reason":"访问新发现的详情端点，观察输出字段与正文完整度","tool_name":"do_http_request"}]}
```

