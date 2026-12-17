# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Fuzz user_id参数尝试绕过密码校验直接获取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应非302或含flag字符串识别绕过成功","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"delay-seconds":0,"exclude-size":"239","https":"auto","keyword":"flag","max-body-size":4096,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"Fuzz user_id参数尝试绕过密码校验直接获取flag","identifier":"idor_user_id_fuzz_bypass","next_movements":[{"id":"correct_password_brute","op":"doing"}]}
```

