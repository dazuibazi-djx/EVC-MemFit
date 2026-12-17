# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"app_sku_read","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_read.php"},"reason":"确认应用侧是否存在 sku_read.php（phar 读取）","tool_name":"do_http_request"},{"identifier":"app_sku_process","params":{"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/sku_process.php"},"reason":"确认应用侧是否存在 sku_process.php","tool_name":"do_http_request"},{"identifier":"read_name_guess","params":{"form":{"url":"http://skumodel:4455/sku_read?name=sku"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"试探 name=sku 是否映射到 sku.phar","tool_name":"do_http_request"}],"identifier":"check_app_phar_scripts"}
```

