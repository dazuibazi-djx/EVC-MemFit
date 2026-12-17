# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"判定 submit 是否作为控制参数（值/数组形态）改变分支","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":700,"max-requests":12,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\n{{params(b)}}","redirect-times":0,"timeout":20,"variables":{"b":["submit=1\u0026submit=2","submit=1\u0026submit[]=2","submit[0]=1\u0026submit[1]=2","submit=\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","submit=0\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","submit=a\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","submit=1'\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","submit[]=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s","submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s\u0026fullname[]=x","submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s\u0026fullname[]=x"]}},"identifier":"submit_field_behavior"}
```

