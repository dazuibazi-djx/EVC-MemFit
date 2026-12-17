# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned to observe boolean blind SQLi differences","directly_call_identifier":"test_sqli_boolean_blind_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test%27+AND+%271%27%3D%271","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

