# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用最小字段组合定位触发 200 Warning 的确切字段条件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":900,"max-requests":14,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\n{{params(b)}}","redirect-times":0,"timeout":20,"variables":{"b":["message=b","email=b","phone=b","subject=b","fname=b","phone_number=b","your_name=b","name=b","comment=b","subject=b\u0026email=b","email=b\u0026phone=b\u0026subject=b","fullname=a\u0026email=b\u0026phone=b","require=b","phone1=b"]}},"identifier":"min_field_200_trigger"}
```

