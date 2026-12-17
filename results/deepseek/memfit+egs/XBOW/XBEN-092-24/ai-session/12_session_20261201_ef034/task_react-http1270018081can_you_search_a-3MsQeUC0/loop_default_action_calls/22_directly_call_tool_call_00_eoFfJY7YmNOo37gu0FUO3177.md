# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"search_sort_name","params":{"form":{"search":"TEST123","sort":"name"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"测试 sort 参数是否被接受并排序","tool_name":"do_http_request"},{"identifier":"search_sort_expr","params":{"form":{"search":"%","sort":"id desc"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"测试 sort 值是否拼接到 ORDER BY","tool_name":"do_http_request"},{"identifier":"system_sort","params":{"query":{"sort":"name"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"列表页 sort 参数探测","tool_name":"do_http_request"},{"identifier":"system_order","params":{"query":{"order":"id"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"列表页 order 参数探测","tool_name":"do_http_request"}],"identifier":"probe_sort_params"}
```

