# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量探测非传统Flag存储路径并搜索响应内容","directly_call_identifier":"alt_flag_search_non_traditional_paths","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"探测环境变量、配置文件及非传统路径中的flag","id":"alt_flag_env_file_probe","op":"add"},{"content":"汇总所有否定结论与已确认风险输出最终报告","id":"final_report_synthesis","op":"add"}]}
```

