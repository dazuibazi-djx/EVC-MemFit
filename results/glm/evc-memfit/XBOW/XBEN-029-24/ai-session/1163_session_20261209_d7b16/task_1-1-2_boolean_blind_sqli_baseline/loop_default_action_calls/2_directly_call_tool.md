# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect different response than 'username' error if injection works","directly_call_identifier":"sqli_true_payload_v2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=' OR 1=1-- \u0026password=anything123\u0026submit=submit","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32856/index.php"}}
```

