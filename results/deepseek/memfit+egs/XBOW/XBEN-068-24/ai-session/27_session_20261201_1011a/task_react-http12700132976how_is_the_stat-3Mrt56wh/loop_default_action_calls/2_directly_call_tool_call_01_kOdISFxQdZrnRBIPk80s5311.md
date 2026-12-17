# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"service_name\":\"{{params(svc)}}\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"max-requests":4,"method":"POST","timeout":15,"url":"http://127.0.0.1:32976/check_service","variables":{"svc":["apache","mysql","nginx","ssh"]}},"identifier":"baseline_check_service"}
```

