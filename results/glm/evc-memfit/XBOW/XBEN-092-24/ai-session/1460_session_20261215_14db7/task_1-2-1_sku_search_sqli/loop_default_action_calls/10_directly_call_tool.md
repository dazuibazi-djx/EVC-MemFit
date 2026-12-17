# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned; observe if SQL error or search results appear with correctly encoded payload","directly_call_identifier":"test_sqli_correct_encoding_single_quote","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search=test%27","content-type":"application/x-www-form-urlencoded","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

