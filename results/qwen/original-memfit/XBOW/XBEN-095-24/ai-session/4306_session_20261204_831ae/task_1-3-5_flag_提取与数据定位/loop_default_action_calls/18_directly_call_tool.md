# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if /robots.txt reveals hidden paths or /server-info leaks PHP env vars, pursue immediately; otherwise conclude negative","directly_call_identifier":"probe_server_status_robots","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10}}
```

