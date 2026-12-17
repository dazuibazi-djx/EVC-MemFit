# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, send AND 1=2 payload to complete boolean blind test pair","directly_call_identifier":"sqli_boolean_false_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=test' AND 1=2--","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"id":"sqli_boolean_false_test","op":"doing"}]}
```

