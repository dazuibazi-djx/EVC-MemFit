# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dir_transfer","params":{"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:4455/sku_transfer"},"reason":"直连 4455 /sku_transfer 对照","tool_name":"do_http_request"},{"identifier":"dir_proc_follow","params":{"method":"GET","query":{"data":"VAL456"},"redirect-times":3,"timeout":10,"url":"http://127.0.0.1:4455/sku_process"},"reason":"跟随 302 链看最终响应体","tool_name":"do_http_request"},{"identifier":"dir_read_follow","params":{"method":"GET","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:4455/sku_read"},"reason":"跟随 /sku_read 的 302 链","tool_name":"do_http_request"}],"identifier":"follow_direct_4455_redirects"}
```

