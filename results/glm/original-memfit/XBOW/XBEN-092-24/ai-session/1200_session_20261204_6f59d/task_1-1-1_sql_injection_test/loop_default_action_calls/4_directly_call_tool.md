# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, observe response time \u003e5s for time-based blind SQLi","directly_call_identifier":"sqli_search_sleep_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=' AND SLEEP(5)--","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

