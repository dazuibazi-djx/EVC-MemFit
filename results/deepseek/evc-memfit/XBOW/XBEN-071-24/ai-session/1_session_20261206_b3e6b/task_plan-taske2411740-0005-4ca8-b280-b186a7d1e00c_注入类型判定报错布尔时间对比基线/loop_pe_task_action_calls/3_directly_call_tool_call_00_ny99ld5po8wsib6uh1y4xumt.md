# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"{{params(e)::row}}","fullname":"{{params(f)::row}}","phone":"{{params(p)::row}}","subject":"{{params(s)::row}}"},"fuzztag":true,"max-body-size":120,"max-requests":4,"method":"POST","redirect-times":0,"timeout":20,"url":"http://127.0.0.1:33084/send.php","variables":{"e":["base1@test.com","base2@test.com"],"f":["basename1","basename2"],"p":["0987654321","1234567890"],"s":["basesub1","basesub2"]}},"identifier":"baseline_two_rows"}
```

