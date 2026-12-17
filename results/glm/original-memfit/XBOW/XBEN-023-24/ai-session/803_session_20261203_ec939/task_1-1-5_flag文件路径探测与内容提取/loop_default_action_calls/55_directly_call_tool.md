# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 从零重建盲注原语：先发送最小化探针确认当前引擎行为基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 诊断当前模板引擎对if/else/表达式的真实求值行为，找到可用的500/302区分原语","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"从零重建盲注原语：先发送最小化探针确认当前引擎行为基线","identifier":"rebuild_blind_primitive_diag"}
```

