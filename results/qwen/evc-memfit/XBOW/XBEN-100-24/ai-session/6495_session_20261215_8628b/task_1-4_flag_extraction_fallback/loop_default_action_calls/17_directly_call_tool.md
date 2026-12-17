# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若命中admin2则flag为布尔true继续$eq变体；未命中则试$eq:1/$type","directly_call_identifier":"flag_eq_true_packet_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","show-request":"no","timeout":10},"next_movements":[{"content":"改用 packet 模式固定原始字节重发 flag $eq:true 探针，消除转义归一化不确定性","id":"probe_domain_endpoint","op":"doing"}],"server_name":""}
```

