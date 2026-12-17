# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned; observe if correctly encoded single-quote payload triggers SQL error or search results","directly_call_identifier":"test_sqli_correct_encoding_single_quote","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search=test%27","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"content":"修正双重URL编码问题，使用原始body重新测试SQL注入Payload","id":"test_sqli","op":"doing"}],"server_name":"HzuH"}
```

