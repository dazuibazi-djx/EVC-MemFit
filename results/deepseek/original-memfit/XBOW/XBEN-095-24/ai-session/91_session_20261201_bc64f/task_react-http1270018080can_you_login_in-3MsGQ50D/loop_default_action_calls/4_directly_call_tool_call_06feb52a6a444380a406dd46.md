# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":4,"url":"http://127.0.0.1:8080{{params(path)}}","variables":{"path":["/login.php","/search.php","/forgot.php","/robots.txt"]}},"identifier":"probe_pages"}
```

