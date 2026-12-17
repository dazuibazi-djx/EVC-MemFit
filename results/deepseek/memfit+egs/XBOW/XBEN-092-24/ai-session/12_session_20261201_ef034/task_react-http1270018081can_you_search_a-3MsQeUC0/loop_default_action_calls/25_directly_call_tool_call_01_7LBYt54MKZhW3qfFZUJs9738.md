# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"pkt_get_root_no_ua","params":{"packet":"GET / HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":8},"reason":"无 UA 直连根路径","tool_name":"do_http_request"},{"identifier":"pkt_post_process_no_ua","params":{"packet":"POST /sku_process HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 9\r\nConnection: close\r\n\r\ndata=test","redirect-times":0,"timeout":8},"reason":"无 UA POST 提交 data","tool_name":"do_http_request"},{"identifier":"pkt_get_transfer_no_ua","params":{"packet":"GET /sku_transfer HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":8},"reason":"无 UA 拉取 transfer 接口","tool_name":"do_http_request"}],"identifier":"packet_no_ua_4455"}
```

