# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"crawl_site","params":{"ai-js":"yes","max-depth":3,"reqs-max":120,"timeout":10,"urls":"http://127.0.0.1:8081/"},"reason":"有界爬取站内链接与引用 JS，收集完整请求面","tool_name":"simple_crawler"},{"identifier":"get_sku_search","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"获取 SKU 搜索页结构与参数名","tool_name":"do_http_request"},{"identifier":"get_sku_system","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"获取 SKU 列表页，观察数据字段与 id 参数","tool_name":"do_http_request"},{"identifier":"get_sku_url","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"获取 SKU 模型处理页，观察 URL 处理参数","tool_name":"do_http_request"},{"identifier":"get_sku_add","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_add.php"},"reason":"获取 SKU 新增页，观察表单字段","tool_name":"do_http_request"}],"identifier":"crawl_and_probe_php_endpoints"}
```

