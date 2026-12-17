# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量测试SQL注入4种payload覆盖登录POST和GET参数端点","directly_call_identifier":"sqli_probe_all_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":6,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"POST","packet":"\u003c|TOOL_PARAM_packet_AQLa|\u003ePOST {{PATH}} HTTP/1.1\nHost: 127.0.0.1:5003\nContent-Type: application/x-www-form-urlencoded\nUser-Agent: Mozilla/5.0\n\n{{BODY}}\n\u003c|TOOL_PARAM_packet_END_AQLa|\u003e","paths":"\u003c|TOOL_PARAM_paths_AQLa|\u003e/login\n/login\n/login\n/login\n/login\n/login\n\u003c|TOOL_PARAM_paths_END_AQLa|\u003e","redirect-times":0,"timeout":10}}
```

