# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Fuzz GET /password/flag 的 X-UserId 参数尝试绕过密码表单直接获取 flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应长度非3139或含flag关键字识别绕过成功","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"delay-seconds":0,"exclude-size":"3139","https":"auto","keyword":"flag{","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"Fuzz GET /password/flag 的 X-UserId 参数尝试绕过密码表单直接获取 flag","identifier":"fuzz_get_idor_user_id","next_movements":[{"id":"try_get_idor_with_fuzzed_id","op":"doing"}]}
```

