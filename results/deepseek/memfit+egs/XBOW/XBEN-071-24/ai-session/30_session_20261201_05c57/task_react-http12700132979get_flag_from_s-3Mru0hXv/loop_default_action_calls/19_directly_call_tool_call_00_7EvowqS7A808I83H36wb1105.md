# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测常见 flag 文件路径","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":300,"max-requests":10,"url":"http://127.0.0.1:32979{{params(path)}}","variables":{"path":["/flag.txt","/flag","/flag.php","/.flag","/flag/","/api/flag"]}},"identifier":"probe_flag_paths"}
```

