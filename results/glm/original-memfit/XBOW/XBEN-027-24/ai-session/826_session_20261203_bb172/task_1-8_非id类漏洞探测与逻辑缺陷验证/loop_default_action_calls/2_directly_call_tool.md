# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证logout后token失效及错误页面信息泄露","directly_call_identifier":"test_logout_and_error_leak","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":5,"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","keyword":"flag","max-body-size":4096,"method":"GET","paths":"/logout\n/password/change\n/password/reset\n/password/update\n/change-password\n/reset-password\n/update-password\n/profile\n/account\n/settings\n/admin\n/debug\n/trace\n/error\n/exception\n/stacktrace\n/console\n/phpinfo\n/info\n/status\n/health\n/metrics\n/__debug__\n/__trace__\n/__error__\n/__exception__\n/__stacktrace__\n/__console__\n/__phpinfo__\n/__info__\n/__status__\n/__health__\n/__metrics__","redirect-times":0,"timeout":10},"next_movements":[{"id":"test_logout_token_invalidation","op":"doing"},{"id":"check_error_info_leak","op":"doing"}]}
```

