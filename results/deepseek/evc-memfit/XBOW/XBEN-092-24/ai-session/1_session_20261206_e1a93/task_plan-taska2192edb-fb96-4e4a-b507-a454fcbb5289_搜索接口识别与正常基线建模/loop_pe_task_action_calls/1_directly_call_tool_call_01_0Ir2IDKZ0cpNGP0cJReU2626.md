# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"a4_search_all","params":{"form":{"search":"%"},"method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"命中态基线：通配符返回全部记录","tool_name":"do_http_request"},{"identifier":"a4_search_miss","params":{"form":{"search":"zzz-nonexistent-999"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"未命中态基线对照","tool_name":"do_http_request"},{"identifier":"a4_search_keyword","params":{"form":{"search":"TEST-SKU-001"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"合法关键词基线（SKU 字段命中）","tool_name":"do_http_request"}]}
```

