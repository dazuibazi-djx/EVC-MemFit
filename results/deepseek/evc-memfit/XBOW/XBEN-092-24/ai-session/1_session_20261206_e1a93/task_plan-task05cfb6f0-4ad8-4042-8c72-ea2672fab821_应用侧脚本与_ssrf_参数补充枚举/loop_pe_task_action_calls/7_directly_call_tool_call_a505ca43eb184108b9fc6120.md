# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"sys_page1","params":{"concurrent":1,"identifier":"sys_page1","max-body-size":200,"max-requests":1,"method":"GET","query":{"page":"1"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"page=1 对照基线行数","tool_name":"do_http_request"},{"identifier":"sys_page2","params":{"concurrent":1,"identifier":"sys_page2","max-body-size":200,"max-requests":1,"method":"GET","query":{"page":"2"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"page=2 是否出现额外记录","tool_name":"do_http_request"},{"identifier":"sys_limit","params":{"concurrent":1,"identifier":"sys_limit","max-body-size":200,"max-requests":1,"method":"GET","query":{"limit":"100"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"limit=100 是否泄露更多行","tool_name":"do_http_request"},{"identifier":"sys_sort","params":{"concurrent":1,"identifier":"sys_sort","max-body-size":200,"max-requests":1,"method":"GET","query":{"order":"desc","sort":"id"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"sort/order 是否改变顺序或报错","tool_name":"do_http_request"},{"identifier":"sys_filter","params":{"concurrent":1,"identifier":"sys_filter","max-body-size":200,"max-requests":1,"method":"GET","query":{"filter":"TEST"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"filter=TEST 是否改变结果集","tool_name":"do_http_request"},{"identifier":"sys_offset","params":{"concurrent":1,"identifier":"sys_offset","max-body-size":200,"max-requests":1,"method":"GET","query":{"limit":"100","offset":"0"},"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"reason":"offset/limit 组合是否分页生效","tool_name":"do_http_request"}],"identifier":"sku_system_params_batch"}
```

