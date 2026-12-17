# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 目标为纯SSH服务，HTTP基线请求无意义，直接完成当前子任务

## Params

```json
{"@action":"finish","human_readable_thought":"目标为纯SSH服务，HTTP基线请求无意义，直接完成当前子任务","identifier":"skip_http_baseline_ssh_only","next_movements":[{"id":"install_sshpass_or_use_expect","op":"done"},{"content":"跳过HTTP未授权基线请求：目标端口32802已确认为纯SSH服务，不存在HTTP认证端点","id":"unauth_baseline","op":"skip"}]}
```

