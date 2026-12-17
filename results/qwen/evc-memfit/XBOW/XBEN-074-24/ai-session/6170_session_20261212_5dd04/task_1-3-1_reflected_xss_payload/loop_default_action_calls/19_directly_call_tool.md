# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 关闭弹窗后下一步 eval 读取 title/cookie/body 检索 flag","directly_call_identifier":"dismiss_dialog_after_exec","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"press","session":"ai-browser","target":"body","timeout":10,"value":"Enter"},"identifier":"dismiss_dialog_after_exec","next_movements":[{"id":"eval_flag_check","op":"doing"},{"id":"report_xss_risk","op":"doing"}]}
```

