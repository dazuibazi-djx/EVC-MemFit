# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_sku_search","params":{"timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"获取 SKU 搜索页 HTML 与表单字段","tool_name":"do_http_request"},{"identifier":"get_sku_url","params":{"timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"获取 SKU 模型处理页 HTML (Twig 相关入口)","tool_name":"do_http_request"},{"identifier":"get_sku_system","params":{"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"获取 SKU 列表页 HTML","tool_name":"do_http_request"},{"identifier":"get_sku_add","params":{"timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"reason":"获取 SKU 添加页 HTML 与表单字段","tool_name":"do_http_request"}],"identifier":"fetch_sku_pages"}
```

