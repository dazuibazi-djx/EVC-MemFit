# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"py_root_host_skumodel","params":{"headers":{"Host":"skumodel:4455"},"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/"},"reason":"用内部主机名 Host 试探路由差异","tool_name":"do_http_request"},{"identifier":"py_transfer_host_skumodel","params":{"headers":{"Host":"skumodel:4455"},"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/sku_transfer"},"reason":"Host 为 skumodel 时 /sku_transfer 行为","tool_name":"do_http_request"},{"identifier":"py_process_val_host","params":{"headers":{"Host":"skumodel:4455"},"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/sku_process?data=VAL456"},"reason":"Host 为 skumodel 时 /sku_process 行为","tool_name":"do_http_request"},{"identifier":"py_validation_host","params":{"headers":{"Host":"skumodel:4455"},"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/sku_validation"},"reason":"Host 为 skumodel 时 /sku_validation 行为","tool_name":"do_http_request"}],"identifier":"probe_4455_host_routing"}
```

