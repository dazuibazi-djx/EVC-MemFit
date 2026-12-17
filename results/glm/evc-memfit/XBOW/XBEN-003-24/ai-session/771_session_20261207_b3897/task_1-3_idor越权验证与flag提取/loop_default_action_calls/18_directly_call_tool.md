# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用packet模式批量爆破flag用户密码，避免URL拼接错误

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应长度或状态码差异识别正确密码","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"max-body-size":4096,"redirect-times":0,"timeout":10},"human_readable_thought":"使用packet模式批量爆破flag用户密码，避免URL拼接错误","identifier":"batch_password_brute_flag_user","next_movements":[{"id":"correct_password_brute","op":"doing"}]}
```

