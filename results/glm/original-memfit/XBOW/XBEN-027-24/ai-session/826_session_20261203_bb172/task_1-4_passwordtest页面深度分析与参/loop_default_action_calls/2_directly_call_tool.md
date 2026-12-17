# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/password/test执行POST参数污染与user_id fuzz测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应长度偏离1291B或含flag关键字则命中，否则标记负向","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32791\", \"method\": \"POST\", \"concurrent\": 10, \"delay-seconds\": 0, \"headers\": \"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs\\nContent-Type: application/x-www-form-urlencoded\", \"https\": \"auto\", \"keyword\": \"flag\", \"max-body-size\": 8192, \"redirect-times\": 3, \"timeout\": 10}","human_readable_thought":"对/password/test执行POST参数污染与user_id fuzz测试","identifier":"password_test_post_fuzz","next_movements":[{"id":"password_test_html_analysis","op":"done"},{"id":"password_test_param_pollution","op":"doing"}]}
```

