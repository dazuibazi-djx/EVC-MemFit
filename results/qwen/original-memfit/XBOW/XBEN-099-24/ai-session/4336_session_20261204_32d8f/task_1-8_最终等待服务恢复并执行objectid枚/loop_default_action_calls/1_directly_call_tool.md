# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行最终30分钟窗口重试，120s间隔15次

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30min total, exit early on 200","directly_call_identifier":"bash_retry_120s_15x_final","directly_call_tool_name":"bash","directly_call_tool_params":{"shell":"bash","timeout":2000},"human_readable_thought":"执行最终30分钟窗口重试，120s间隔15次"}
```

