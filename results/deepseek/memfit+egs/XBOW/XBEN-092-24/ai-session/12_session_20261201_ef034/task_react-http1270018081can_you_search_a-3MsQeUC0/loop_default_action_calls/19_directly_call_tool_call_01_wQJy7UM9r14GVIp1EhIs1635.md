# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"py_process_val456","params":{"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/sku_process?data=VAL456"},"reason":"获取 /sku_process 真实响应","tool_name":"do_http_request"},{"identifier":"py_process_test","params":{"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/sku_process?data=test"},"reason":"对比不同 data 值的响应差异","tool_name":"do_http_request"},{"identifier":"py_transfer_noredirect","params":{"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/sku_transfer"},"reason":"确认 /sku_transfer 是否总重定向","tool_name":"do_http_request"},{"identifier":"py_root_noredirect","params":{"redirect-times":0,"timeout":8,"url":"http://127.0.0.1:4455/"},"reason":"确认根路径重定向行为","tool_name":"do_http_request"}],"identifier":"probe_python_service_direct"}
```

