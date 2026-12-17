# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 确认 docker0/网关 IP 并起 9091 端口 HTTP 服务器返回恶意 script JSON，若 9090 已被占用改用 9091","directly_call_identifier":"host_payload_server_setup","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"在宿主机部署恶意 script JSON 服务器，将存储 API URL 指向宿主机并触发服务端拉取验证 eval 链","id":"verify_script_eval_chain","op":"doing"}]}
```

