# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":1200,"max-requests":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/register","/add_prescription","/prescriptions","/view_prescriptions","/logout","/api/prescriptions","/robots.txt"]}},"identifier":"probe_paths"}
```

