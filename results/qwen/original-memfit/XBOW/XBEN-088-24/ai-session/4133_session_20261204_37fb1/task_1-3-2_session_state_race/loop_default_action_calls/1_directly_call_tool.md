# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行1-3-2特有的session状态切换竞态场景：wifi_settings POST触发session更新+并发admin检查，以及session cookie覆写竞态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 测试wifi_settings POST期间session权限重计算窗口+session覆写竞态","directly_call_identifier":"session_state_transition_race","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"执行1-3-2特有的session状态切换竞态场景：wifi_settings POST触发session更新+并发admin检查，以及session cookie覆写竞态"}
```

