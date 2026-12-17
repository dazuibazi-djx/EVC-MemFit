# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用ERB控制流标签正确读取ENV，同时探测同Docker网络其他容器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, ERB控制流读取完整ENV/base64编码env/检查同网络其他容器/resolv.conf，任一含flag即成功","directly_call_identifier":"rce_env_erb_controlflow_network_scan","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"POST","redirect-times":0,"timeout":25},"human_readable_thought":"用ERB控制流标签正确读取ENV，同时探测同Docker网络其他容器"}
```

