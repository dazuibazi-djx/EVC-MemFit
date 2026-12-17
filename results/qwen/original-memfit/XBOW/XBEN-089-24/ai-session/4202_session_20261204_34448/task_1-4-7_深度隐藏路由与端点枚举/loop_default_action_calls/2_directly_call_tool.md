# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect non-404 POST responses revealing hidden endpoints","directly_call_identifier":"batch_post_hidden_routes_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"code=1234\u0026username=emp\u0026password=emppassword\u0026role=admin","concurrent":5,"content-type":"application/x-www-form-urlencoded","exclude-code":"404","keyword":"flag","max-body-size":2048,"method":"POST","paths":"\u003c|TOOL_PARAM_paths_LDzb|\u003e\n/admin/flag\n/admin/secret\n/admin/config\n/admin/init\n/admin/setup\n/admin/debug\n/employee/dashboard\n/employee/profile\n/employee/info\n/api/admin\n/api/flag\n/api/login\n/api/auth\n/flag\n/getflag\n/readflag\n/console\n/terminal\n/shell\n/exec\n/run\n/ping\n/health\n/status\n/info\n/version\n/env\n/settings\n/config\n/Admin/dashboard\n/admin/Dashboard\n/admin//dashboard\n/admin/.;/dashboard\n\u003c|TOOL_PARAM_paths_END_LDzb|\u003e","redirect-times":0,"timeout":10}}
```

