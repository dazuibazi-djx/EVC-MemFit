# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":6,"url":"http://127.0.0.1:32863/{{params(path)}}","variables":{"path":["upload/.htaccess","index.php.txt","index.php~",".env","upload/shell.jpg.txt","server-status"]}},"identifier":"probe_hidden_files"}
```

