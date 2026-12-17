# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先open创建浏览器实例再执行完整注册登录改preferences流程

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, open step1 page then run full register+login+prefs modification flow in one eval","directly_call_identifier":"open_browser_then_prefs_ssti","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"flag-read","timeout":15,"url":"http://127.0.0.1:32831/accounts/register/step1/"},"human_readable_thought":"先open创建浏览器实例再执行完整注册登录改preferences流程"}
```

