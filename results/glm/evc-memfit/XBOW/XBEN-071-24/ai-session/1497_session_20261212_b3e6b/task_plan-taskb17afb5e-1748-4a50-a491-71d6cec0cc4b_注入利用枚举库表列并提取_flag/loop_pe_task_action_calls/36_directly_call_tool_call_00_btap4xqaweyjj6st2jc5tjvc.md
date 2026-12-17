# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"最小化触发 200 Warning 页面的字段组合，锁定差异条件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":900,"max-requests":12,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\n{{params(b)}}","redirect-times":0,"timeout":20,"variables":{"b":["submit=1","submit=1\u0026message=9","submit=1\u0026message=9\u0026email=e","submit=1\u0026message=9\u0026email=e\u0026phone=1","submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s\u0026x=1","subject=1\u0026message=9\u0026email=e\u0026phone=1","phone=1\u0026message=9\u0026email=e\u0026subject=s"]}},"identifier":"trigger_minimization"}
```

