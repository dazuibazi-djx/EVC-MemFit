# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if search param renders Twig template syntax or returns calculated result","directly_call_identifier":"probe_sku_search_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=%7B%7B7*7%7D%7D","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

