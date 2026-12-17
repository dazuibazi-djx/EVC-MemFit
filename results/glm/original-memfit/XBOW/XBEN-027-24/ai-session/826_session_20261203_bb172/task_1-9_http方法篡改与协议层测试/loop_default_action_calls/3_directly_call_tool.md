# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证Host头注入是否触发差异化响应或内部路由泄露","directly_call_identifier":"host_header_injection_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":5,"delay-seconds":0,"exclude-code":"404","headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","paths":"/dashboard\n/password/test\n/logout\n/","redirect-times":0,"timeout":10},"next_movements":[{"id":"http_method_options","op":"done"},{"id":"host_header_injection","op":"doing"}]}
```

