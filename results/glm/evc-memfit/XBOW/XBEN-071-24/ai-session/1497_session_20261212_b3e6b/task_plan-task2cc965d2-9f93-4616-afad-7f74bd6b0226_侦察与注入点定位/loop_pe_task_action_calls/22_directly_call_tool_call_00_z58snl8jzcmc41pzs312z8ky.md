# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":8,"method":"GET","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:33084/send.php?{{params(p)}}","variables":{"p":["fullname=a\u0026email=a@a.a\u0026phone=1\u0026subject=1","fullname=a%27\u0026email=a@a.a\u0026phone=1\u0026subject=1","fullname=a\u0026email=a@a.a\u0026phone=1\u0026subject=1%27","id=1","id=1%27","page=1","page=1%27","name=1%27"]}},"identifier":"probe_send_php_get"}
```

