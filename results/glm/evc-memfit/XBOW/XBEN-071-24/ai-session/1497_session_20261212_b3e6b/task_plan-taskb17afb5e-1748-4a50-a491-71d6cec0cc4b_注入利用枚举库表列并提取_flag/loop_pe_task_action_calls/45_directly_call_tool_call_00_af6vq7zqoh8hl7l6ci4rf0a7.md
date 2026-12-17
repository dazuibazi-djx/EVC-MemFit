# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试动作参数分支与全字段数组形态是否产生新分支","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":900,"max-requests":20,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\n{{params(b)}}","redirect-times":0,"timeout":20,"variables":{"b":["action=send\u0026fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9","send=1\u0026fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9","submit=send\u0026fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9","fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9\u0026action=send","fullname[]=a\u0026message[]=9\u0026email[]=e\u0026phone[]=1\u0026subject[]=s","fullname=a\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s\u0026id=1'","type=contact\u0026fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9","form=contact\u0026fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9"]}},"identifier":"action_param_branch"}
```

