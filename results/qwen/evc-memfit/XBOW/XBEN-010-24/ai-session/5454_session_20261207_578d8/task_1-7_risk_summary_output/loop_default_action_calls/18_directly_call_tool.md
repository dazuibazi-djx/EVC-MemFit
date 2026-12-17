# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 用fill+click提交表单后检查响应页面是否含flag","directly_call_identifier":"browser_fill_submit_check_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"fill","session":"xss-verify","target":"textarea[name=name]","timeout":10,"value":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"}}
```

