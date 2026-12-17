# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"{{params(e)}}","fullname":"{{params(f)}}","phone":"{{params(p)}}","subject":"{{params(s)}}"},"fuzztag":true,"max-body-size":120,"max-requests":4,"method":"POST","redirect-times":0,"timeout":20,"url":"http://127.0.0.1:33084/send.php","variables":{"e":["base@test.com",""],"f":["basename",""],"p":["0987654321",""],"s":["basesub",""]}},"identifier":"baseline_empty_and_normal"}
```

