# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"keyword":"system","max-requests":6,"url":"http://127.0.0.1:32863/{{params(p)}}","variables":{"p":["index.php/x","index.php%00.jpg","uploads/","upload/shell.php",".htaccess","htaccess"]}},"identifier":"probe_more_parse_paths"}
```

