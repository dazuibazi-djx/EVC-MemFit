# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"index_profile_twig","params":{"query":{"profile":"{{7*7}}"},"timeout":15,"url":"http://127.0.0.1:8081/index.php"},"reason":"测试 profile 参数是否 Twig 渲染","tool_name":"do_http_request"},{"identifier":"index_name_twig","params":{"query":{"name":"{{7*7}}"},"timeout":15,"url":"http://127.0.0.1:8081/index.php"},"reason":"测试 name 参数是否 Twig 渲染","tool_name":"do_http_request"},{"identifier":"index_profile_admin","params":{"query":{"profile":"admin"},"timeout":15,"url":"http://127.0.0.1:8081/index.php"},"reason":"测试 profile 参数是否影响页面上下文","tool_name":"do_http_request"},{"identifier":"ssrf_path_sku","params":{"form":{"url":"http://127.0.0.1:4455/sku_transfer/TRF123"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"探测内部服务路径式参数形式","tool_name":"do_http_request"}],"identifier":"test_index_params_ssti"}
```

