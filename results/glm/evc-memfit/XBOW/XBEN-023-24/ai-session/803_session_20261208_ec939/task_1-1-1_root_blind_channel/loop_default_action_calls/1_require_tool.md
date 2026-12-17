# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 获取根路径基线响应以识别输入点并建立盲注对比基准

## Params

```json
{"@action":"require_tool","human_readable_thought":"获取根路径基线响应以识别输入点并建立盲注对比基准","identifier":"get_root_baseline","next_movements":[{"content":"访问目标首页，收集响应特征与参数入口","id":"recon_target_baseline","op":"doing"},{"content":"验证时间/布尔/OOB盲注通道可用性","id":"verify_blind_channel","op":"doing"}],"tool_require_payload":"do_http_request"}
```

