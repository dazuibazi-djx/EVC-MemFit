# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"test@test.com","fullname":"testname","phone":"{{params(p)}}","subject":"hello"},"fuzztag":true,"max-requests":6,"method":"POST","redirect-times":0,"timeout":20,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["1234567890","1234567890'","1234567890''","1234567890\\","1234567890' AND '1'='1","1234567890' AND '1'='2"]}},"identifier":"probe_phone_injection"}
```

