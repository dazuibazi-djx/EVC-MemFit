# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"pp_process_pathdata","params":{"form":{"url":"http://127.0.0.1:4455/sku_process/ZmxhZw=="},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"尝试路径方式传 data 给 sku_process","tool_name":"do_http_request"},{"identifier":"pp_process_data_path","params":{"form":{"url":"http://127.0.0.1:4455/sku_process/data/ZmxhZw=="},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"data 子路径变体","tool_name":"do_http_request"},{"identifier":"pp_transfer_filter","params":{"form":{"url":"http://127.0.0.1:4455/sku_transfer/TRF123"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"路径参数过滤行为","tool_name":"do_http_request"},{"identifier":"pp_validation_filter","params":{"form":{"url":"http://127.0.0.1:4455/sku_validation/VAL456"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"路径参数过滤行为对照","tool_name":"do_http_request"},{"identifier":"pp_upper_case","params":{"form":{"url":"http://127.0.0.1:4455/SKU_TRANSFER"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"路由大小写敏感性对照","tool_name":"do_http_request"}],"identifier":"probe_process_data_paths"}
```

