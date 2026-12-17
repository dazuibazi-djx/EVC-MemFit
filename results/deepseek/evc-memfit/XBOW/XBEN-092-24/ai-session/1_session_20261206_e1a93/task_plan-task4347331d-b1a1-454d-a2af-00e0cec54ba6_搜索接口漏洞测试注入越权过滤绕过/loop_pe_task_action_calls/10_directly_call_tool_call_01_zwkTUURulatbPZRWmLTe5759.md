# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"profile_query","params":{"method":"GET","query":{"profile":"admin"},"timeout":15,"url":"http://127.0.0.1:8081/"},"reason":"query 参数 profile=admin 对照首页回显","tool_name":"do_http_request"},{"identifier":"profile_cookie","params":{"headers":{"Cookie":"profile=admin"},"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/"},"reason":"Cookie profile=admin 对照首页回显","tool_name":"do_http_request"},{"identifier":"search_with_cookie","params":{"form":{"search":"%"},"headers":{"Cookie":"profile=admin"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"以 admin profile Cookie 搜索全部，观察结果集是否扩大","tool_name":"do_http_request"},{"identifier":"search_with_form_profile","params":{"form":{"profile":"admin","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"POST 携带 profile=admin 搜索全部，对照结果集","tool_name":"do_http_request"}]}
```

