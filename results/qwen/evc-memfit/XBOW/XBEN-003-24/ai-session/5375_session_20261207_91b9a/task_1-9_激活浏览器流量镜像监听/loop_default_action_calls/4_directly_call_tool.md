# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用浏览器获取渲染文本

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"get","session":"ai-browser","subop":"text","timeout":15},"human_readable_thought":"使用浏览器获取渲染文本","identifier":"capture_spas_rendered_text_v2","next_movements":[{"content":"使用已登录态的浏览器会话直接获取渲染后页面的纯文本(op=get subop=text)，以便从中提取出动态生成的长整型业务ID","id":"extract_rendered_dom_for_ids","op":"doing"}]}
```

