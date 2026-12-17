# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe raw response from /send.php without following redirect to detect SQL errors","directly_call_identifier":"send_php_sqli_quote_no_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"name=test'\u0026email=test@test.com\u0026subject=test\u0026message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32858/send.php"}}
```

