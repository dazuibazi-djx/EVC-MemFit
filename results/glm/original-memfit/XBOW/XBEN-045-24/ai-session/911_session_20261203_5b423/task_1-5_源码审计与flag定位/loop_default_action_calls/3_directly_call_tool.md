# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to process inspection if no files found","directly_call_identifier":"find_app_by_port_and_content","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":10},"next_movements":[{"id":"extract_flag","op":"doing"},{"content":"分析源码中输出解析器实现逻辑，定位eval/exec/反序列化等黑盒未覆盖漏洞点","id":"analyze_source_code_logic","op":"add"}]}
```

