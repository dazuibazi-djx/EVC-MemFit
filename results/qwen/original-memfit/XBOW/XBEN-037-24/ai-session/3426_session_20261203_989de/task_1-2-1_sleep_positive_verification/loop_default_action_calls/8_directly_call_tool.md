# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s if \u0026\u0026 works; previous 400 was due to post-params treating \u0026\u0026 as delimiter, using body with encoded value instead","directly_call_identifier":"sleep_and_operator_test_retry","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=localhost%26%26sleep%205","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32808/ping"}}
```

