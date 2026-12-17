# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"sys_sort_id","params":{"method":"GET","query":{"sort":"id"},"timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"sku_system.php 是否接受 sort 参数","tool_name":"do_http_request"},{"identifier":"sys_sort_desc","params":{"method":"GET","query":{"sort":"name desc"},"timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"sort 参数值变化是否影响输出","tool_name":"do_http_request"},{"identifier":"sys_order","params":{"method":"GET","query":{"order":"name"},"timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"order 参数探测","tool_name":"do_http_request"},{"identifier":"sys_sort_expr","params":{"method":"GET","query":{"sort":"1,(select 1)"},"timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"sort 表达式注入探测（ORDER BY 拼接）","tool_name":"do_http_request"},{"identifier":"sys_limit","params":{"method":"GET","query":{"limit":"1"},"timeout":15,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"limit 参数探测","tool_name":"do_http_request"}],"identifier":"probe_sku_system_sort_params"}
```

