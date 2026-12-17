# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"rawbody_forward","params":{"packet":"POST /sku_url.php?url=http%3A%2F%2Fskumodel%3A4455%2Fsku_process HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 13\r\n\r\ndata=TESTDATA","timeout":20},"reason":"假设应用用 php://input 作为 POST body 转发，验证 /sku_process 是否收到 data","tool_name":"do_http_request"},{"identifier":"rawbody_ctrl","params":{"packet":"POST /sku_url.php?url=http%3A%2F%2Fskumodel%3A4455%2Fsku_transfer HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 13\r\n\r\ndata=TESTDATA","timeout":20},"reason":"同一转发形态对 /sku_transfer 的对照","tool_name":"do_http_request"}],"identifier":"test_raw_body_forwarding"}
```

