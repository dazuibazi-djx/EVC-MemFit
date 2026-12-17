# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if raw HTTP packet with unencoded {{7*7}} triggers Twig evaluation or returns 49","directly_call_identifier":"probe_sku_search_ssti_raw_packet","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search={{7*7}}","headers":"Content-Type: application/x-www-form-urlencoded","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

