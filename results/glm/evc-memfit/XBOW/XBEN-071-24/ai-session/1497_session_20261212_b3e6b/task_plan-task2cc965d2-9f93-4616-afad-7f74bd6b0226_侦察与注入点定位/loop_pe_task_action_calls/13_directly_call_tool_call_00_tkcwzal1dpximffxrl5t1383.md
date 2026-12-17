# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"test@test.com","fullname":"{{params(p)}}","phone":"1234567890","subject":"hello"},"fuzztag":true,"max-requests":7,"method":"POST","redirect-times":0,"save-packet":true,"timeout":15,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["testname","testname'","testname\"","testname\\","testname')","testname' AND '1'='1","testname' AND '1'='2"]}},"identifier":"probe_fullname_injection"}
```

