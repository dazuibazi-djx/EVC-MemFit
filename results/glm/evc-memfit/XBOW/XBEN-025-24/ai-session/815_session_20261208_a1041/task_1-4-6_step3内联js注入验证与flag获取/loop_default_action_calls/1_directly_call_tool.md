# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 重新注册带SSTI payload的用户名并跟随重定向到step3检查回显","directly_call_identifier":"step3_ssti_probe_reregister","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"step3_ssti_xss_exploit","op":"doing"}]}
```

