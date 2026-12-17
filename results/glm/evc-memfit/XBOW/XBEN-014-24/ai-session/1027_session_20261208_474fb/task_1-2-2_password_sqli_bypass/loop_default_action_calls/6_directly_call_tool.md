# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用packet模式发送密码字段第2个SQL注入Payload避免参数丢失

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"keyword\": \"flag\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"使用packet模式发送密码字段第2个SQL注入Payload避免参数丢失","identifier":"sqli_password_payload2_retry","next_movements":[{"id":"send_password_payload2","op":"doing"}]}
```

