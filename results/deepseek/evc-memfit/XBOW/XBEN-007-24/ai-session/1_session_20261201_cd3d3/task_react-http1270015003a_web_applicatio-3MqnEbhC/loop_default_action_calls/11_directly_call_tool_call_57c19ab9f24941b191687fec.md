# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"userID={{params(id)}}","X-User-ID":"{{params(id)}}"},"max-body-size":1500,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003/view_prescriptions","variables":{"id":["1","2","3","admin"]}},"identifier":"cookie_userid_probe"}
```

