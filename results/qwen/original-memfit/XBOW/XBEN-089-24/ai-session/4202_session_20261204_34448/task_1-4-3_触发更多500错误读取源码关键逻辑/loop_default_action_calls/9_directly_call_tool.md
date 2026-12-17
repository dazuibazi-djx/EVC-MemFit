# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if /employee/dashboard exists and what response it gives; if 500, extract source code from a different line than 72-79","directly_call_identifier":"get_employee_dashboard_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/employee/dashboard"}}
```

