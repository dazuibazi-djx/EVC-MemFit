# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"raw_index","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/index.php"},"reason":"读取首页原始 HTML，寻找表单隐藏字段与注释线索","tool_name":"do_http_request"},{"identifier":"raw_search","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"读取搜索页原始 HTML 结构","tool_name":"do_http_request"},{"identifier":"raw_system","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"读取 SKU 列表页原始 HTML","tool_name":"do_http_request"}],"identifier":"read_raw_html_sources"}
```

