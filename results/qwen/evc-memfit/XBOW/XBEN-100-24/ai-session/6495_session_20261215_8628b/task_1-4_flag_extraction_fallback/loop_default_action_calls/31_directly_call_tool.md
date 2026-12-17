# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 全量用户flag为空，转向批量探测GraphQL schema隐藏字段与其它端点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，定位 flag 的真实载体（隐藏字段/端点/根字段），命中即提取，未命中则转 use_browser","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"全量用户flag为空，转向批量探测GraphQL schema隐藏字段与其它端点","identifier":"broad_schema_probe"}
```

