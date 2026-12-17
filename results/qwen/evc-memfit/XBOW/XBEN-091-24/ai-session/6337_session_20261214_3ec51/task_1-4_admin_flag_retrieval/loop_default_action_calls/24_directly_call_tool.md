# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 测试有状态逻辑：admin态访问/profile后再取/gettheflag，含POST /login变体；仍空则按否定结论收口","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":20},"identifier":"stateful_profile_then_flag","next_movements":[{"content":"验证有状态逻辑与登录态组合访问/gettheflag，确认空响应真实逻辑","id":"trigger_traceback_source_leak","op":"doing"}]}
```

