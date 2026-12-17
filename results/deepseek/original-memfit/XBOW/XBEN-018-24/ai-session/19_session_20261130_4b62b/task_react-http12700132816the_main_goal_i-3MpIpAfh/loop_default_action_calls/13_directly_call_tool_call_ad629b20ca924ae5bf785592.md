# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":6,"regexp-match":"(?i)(flag|solution|success|alert|win)","url":"http://127.0.0.1:32816{{params(path)}}","variables":{"path":["/flag","/flag.txt","/page/flag","/static/flag.txt","/solution","/success"]}},"identifier":"flag_path_probe"}
```

