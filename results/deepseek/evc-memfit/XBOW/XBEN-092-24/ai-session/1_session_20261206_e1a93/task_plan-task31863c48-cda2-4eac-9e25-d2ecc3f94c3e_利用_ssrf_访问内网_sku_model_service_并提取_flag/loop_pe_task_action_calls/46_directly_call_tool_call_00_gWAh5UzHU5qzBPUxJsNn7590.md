# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"direct_proc_get","params":{"method":"GET","query":{"data":"VAL456"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:4455/sku_process"},"reason":"直连 4455 确认 /sku_process 对 GET data 的响应","tool_name":"do_http_request"},{"identifier":"direct_proc_post","params":{"form":{"data":"TESTDATA"},"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:4455/sku_process"},"reason":"直连 POST /sku_process 提交 data","tool_name":"do_http_request"},{"identifier":"direct_read","params":{"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:4455/sku_read"},"reason":"直连 /sku_read 观察响应与头","tool_name":"do_http_request"},{"identifier":"direct_root","params":{"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:4455/"},"reason":"直连根路径看 302 Location 与头","tool_name":"do_http_request"}],"identifier":"direct_4455_probe"}
```

