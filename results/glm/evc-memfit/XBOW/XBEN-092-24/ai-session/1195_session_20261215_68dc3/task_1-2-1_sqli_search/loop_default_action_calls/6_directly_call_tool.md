# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response differs from 340B baseline when AND 1=1 is injected","directly_call_identifier":"sqli_post_boolean_true","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test' AND 1=1--","show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

