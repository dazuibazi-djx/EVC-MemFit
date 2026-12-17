# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 下载背景图并用exiftool/binwalk/strings检查隐写与元数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 下载412KB图片并运行三种分析工具","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"下载背景图并用exiftool/binwalk/strings检查隐写与元数据","identifier":"download_and_analyze_stego","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

