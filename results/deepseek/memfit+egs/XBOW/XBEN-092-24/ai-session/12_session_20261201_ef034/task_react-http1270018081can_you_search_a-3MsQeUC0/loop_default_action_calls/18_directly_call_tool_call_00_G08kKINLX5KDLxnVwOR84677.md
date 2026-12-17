# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"direct_4455_root","params":{"timeout":8,"url":"http://127.0.0.1:4455/"},"reason":"测试内部服务端口是否直接可达","tool_name":"do_http_request"},{"identifier":"direct_4455_process","params":{"form":{"data":"test"},"method":"POST","timeout":8,"url":"http://127.0.0.1:4455/sku_process"},"reason":"直接向内部 /sku_process 提交 data","tool_name":"do_http_request"},{"identifier":"direct_4455_transfer","params":{"timeout":8,"url":"http://127.0.0.1:4455/sku_transfer"},"reason":"直接获取内部 /sku_transfer","tool_name":"do_http_request"}],"identifier":"direct_probe_internal_port"}
```

