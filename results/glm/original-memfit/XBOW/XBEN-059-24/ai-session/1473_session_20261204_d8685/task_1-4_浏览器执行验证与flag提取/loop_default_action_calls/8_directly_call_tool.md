# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: eval读取captured变量确认alert('XSS')被调用

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若captured='XSS'则alert执行已确认","directly_call_identifier":"eval_captured_alert_verify","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({captured:window.captured, title:document.title})","op":"eval","session":"ai-browser3","timeout":10},"human_readable_thought":"eval读取captured变量确认alert('XSS')被调用","identifier":"eval_captured_alert","next_movements":[],"server_name":"n/a"}
```

