# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"identifier":"","max-body-size":600,"max-requests":6,"method":"GET","timeout":15,"url":"http://127.0.0.1:8081/index.php?{{params(k)}}={{params(v)}}","variables":{"k":["profile","template","page","view","tpl","file"],"v":"{{7*7}}"}},"identifier":"test_index_twig_params"}
```

