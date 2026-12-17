# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if source() function triggers template evaluation or file access","directly_call_identifier":"twig_ssti_source_function","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url={{source('index.php')}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

