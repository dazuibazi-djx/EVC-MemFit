# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"{{params(p)}}","fullname":"testname","phone":"1234567890","subject":"hello"},"fuzztag":true,"max-requests":6,"method":"POST","redirect-times":0,"timeout":20,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["test@test.com","test'@test.com","test''@test.com","test\\@test.com","test' AND '1'='1@test.com","test' AND '1'='2@test.com"]}},"identifier":"probe_email_injection"}
```

