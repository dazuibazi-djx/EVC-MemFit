# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用最小字段组合触发 PHP 警告回显，定位 line 20/24 实际读取与 substr 行为","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1600,"max-requests":12,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\n{{params(b)}}","redirect-times":0,"timeout":20,"variables":{"b":["fullname=a\u0026message=b","fullname=a'\u0026message=b","fullname=a\"\u0026message=b","message=b","fullname[]=a\u0026message=b","fullname=a\u0026message[]=b","fullname=%bf%27\u0026message=%bf%27","fullname=a\u0026message=b\u00261=1","fullname=a\u0026message=b\u0026id=1","fullname=a\u0026message=b\u0026token=1","fullname=a\u0026message=b\u0026send=1","fullname=a\u0026message=b\u0026action=send"]}},"identifier":"min_field_warning_probe"}
```

