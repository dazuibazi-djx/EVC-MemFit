# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, looking for any response that is neither 401 nor 500 - different Authorization header formats may bypass the broken Basic Auth handler","directly_call_identifier":"creative_auth_header_bypass","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32840","concurrent":5,"delay-seconds":0,"exclude-code":"401,500","https":"auto","max-body-size":8192,"method":"GET","packet":"GET / HTTP/1.1\nHost: 127.0.0.1:32840\nUser-Agent: Mozilla/5.0\nAuthorization: {{AUTH}}\n","paths":"/\n/\n/\n/\n/\n/\n/","redirect-times":0,"timeout":10}}
```

