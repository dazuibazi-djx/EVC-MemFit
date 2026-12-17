# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if POST to /admin/login and /employee/login (native form action) has different behavior from POST /login","directly_call_identifier":"post_admin_employee_login_direct","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"username=emp\u0026password=emppassword\u0026role=admin","concurrent":5,"content-type":"application/x-www-form-urlencoded","method":"POST","paths":"|-\n    /admin/login\n    /employee/login\n    /admin/dashboard\n    /employee/dashboard\n    /","show-request":"yes","timeout":10}}
```

