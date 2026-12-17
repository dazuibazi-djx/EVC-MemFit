# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证密码重置接口逻辑缺陷及LFI/命令注入payload","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":5,"delay-seconds":0,"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs\nContent-Type: application/x-www-form-urlencoded","keyword":"flag","max-body-size":4096,"method":"POST","redirect-times":3,"timeout":10},"identifier":"test_password_reset_logic_and_lfi","next_movements":[{"id":"test_logout_token_invalidation","op":"done"},{"id":"check_error_info_leak","op":"done"},{"id":"test_password_change_logic","op":"doing"},{"id":"test_lfi_cmd_ssti_ssrf","op":"doing"}]}
```

