# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned; observe if UNION SELECT with 5 columns injects extra rows or causes SQL error","directly_call_identifier":"test_sqli_correct_encoding_union_5cols","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search=test' UNION SELECT 1,2,3,4,5--","content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

