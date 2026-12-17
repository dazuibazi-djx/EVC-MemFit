# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量发送剩余5个Flag猜测Payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含 flag{","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag{","method":"GET","query-params":"filename=flag","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/resource"},"human_readable_thought":"批量发送剩余5个Flag猜测Payload","identifier":"batch_flag_guess_payloads","next_movements":[{"id":"flag_guess_remaining","op":"doing"}]}
```

