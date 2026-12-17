# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"http://skumodel:4455{{params(p)}}"},"fuzztag":true,"identifier":"","max-body-size":0,"max-requests":8,"method":"POST","regexp-match":"Phar|\"status\"|flag\\{","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"p":["/sku_write","/sku_save","/sku_store","/sku_create","/sku_new","/sku_put","/sku_append","/sku_load"]}},"identifier":"sweep_write_endpoints_4455"}
```

