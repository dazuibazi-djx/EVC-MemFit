# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"{{params(p)}}","fullname":"a","phone":"1","subject":"s"},"fuzztag":true,"max-body-size":80,"max-requests":10,"method":"POST","redirect-times":0,"timeout":25,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["e@t.com","e'@t.com","e'-- -@t.com","e' OR '1'='1@t.com","e' AND '1'='1@t.com","e' AND '1'='2@t.com","e'||'@t.com","e' AND SLEEP(3)-- -@t.com","e@t.com' AND (SELECT 1 FROM (SELECT SLEEP(3))x)-- -","e\"@t.com"]}},"identifier":"probe_email_time_boolean"}
```

