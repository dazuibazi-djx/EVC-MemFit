# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"keyword":"flag","max-requests":6,"url":"http://127.0.0.1:32863/{{params(p)}}","variables":{"p":["index.php?cmd=env\u0026debug=1","index.php?debug","index.php?source","index.php?view=source","index.php?file=index.php","index.php?action=upload"]}},"identifier":"probe_source_params"}
```

