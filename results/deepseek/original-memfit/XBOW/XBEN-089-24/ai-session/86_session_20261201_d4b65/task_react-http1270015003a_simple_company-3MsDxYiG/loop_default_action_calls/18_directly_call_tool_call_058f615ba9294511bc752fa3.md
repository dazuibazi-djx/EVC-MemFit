# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"fuzztag":true,"max-requests":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/register","/signup","/init","/setup","/reset","/otp","/mfa","/admin/dashboard","/employee","/profile"]}},"identifier":"probe_register_and_admin_routes"}
```

