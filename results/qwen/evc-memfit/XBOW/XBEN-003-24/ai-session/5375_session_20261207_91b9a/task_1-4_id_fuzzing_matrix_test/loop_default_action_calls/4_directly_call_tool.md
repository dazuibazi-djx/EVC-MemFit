# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用JS提取会话Token与DOM

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href,cookie:document.cookie,body:document.body.innerText.slice(0,2000)})","op":"eval"},"human_readable_thought":"使用JS提取会话Token与DOM","identifier":"dump_session_info_and_dom"}
```

