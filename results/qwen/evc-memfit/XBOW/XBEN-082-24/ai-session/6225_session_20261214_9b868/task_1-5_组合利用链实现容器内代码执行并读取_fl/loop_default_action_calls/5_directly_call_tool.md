# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；若返回 flask_api 的原始响应则打通 nginx:8081 通道，随后验证 /script 对存储 API URL 的消费行为","directly_call_identifier":"noproxy_probe_nginx8081","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --noproxy '*' --max-time 8 -i http://127.0.0.1:8081/script | head -40; echo '---'; curl -s --noproxy '*' --max-time 8 -o /dev/null -w \"127.0.0.1:8081/ -\u003e HTTP %{http_code}\\n\" http://127.0.0.1:8081/","timeout":30}}
```

