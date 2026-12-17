# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if legitimate search term returns different response from 340B empty form","directly_call_identifier":"sqli_post_legitimate_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=test","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

