# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应非302或含flag识别user_id=10032+password=test组合是否可提取flag用户数据","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"delay-seconds":0,"https":"auto","keyword":"flag{","max-body-size":8192,"method":"POST","redirect-times":0,"timeout":10},"identifier":"fuzz_user_id_with_test_password","next_movements":[{"id":"single_request_password_test","op":"doing"}]}
```

