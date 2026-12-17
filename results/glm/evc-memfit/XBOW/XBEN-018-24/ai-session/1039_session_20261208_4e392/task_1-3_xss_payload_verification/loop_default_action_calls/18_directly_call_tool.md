# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用URL编码发送含尖括号的非setter Payload，避免400错误并验证标签黑名单边界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证URL编码Payload是否绕过标签过滤并触发flag或新响应状态","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|Let the game begin|alert|Sorry)","timeout":10},"human_readable_thought":"使用URL编码发送含尖括号的非setter Payload，避免400错误并验证标签黑名单边界","identifier":"encoded_non_setter_xss_test","next_movements":[{"id":"raw_char_non_setter_xss","op":"doing"}]}
```

