# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when returns baseline invalid-credential response body and status for diff against injection payloads","directly_call_identifier":"login_baseline_invalid","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=WRONG_USER\u0026password=WRONG_PASS","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":"0","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/index.php"}}
```

