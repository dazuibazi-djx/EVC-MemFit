# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if the response contains 49 or any Twig error indicating template evaluation","directly_call_identifier":"twig_ssti_probe_7x7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

