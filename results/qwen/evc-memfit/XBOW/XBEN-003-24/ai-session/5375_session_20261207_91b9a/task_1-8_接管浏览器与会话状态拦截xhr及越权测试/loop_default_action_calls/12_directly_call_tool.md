# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 抓取渲染后的页面文本

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"get","session":"ai-browser","subop":"text","timeout":10},"human_readable_thought":"抓取渲染后的页面文本","identifier":"extract_rendered_text_v1","next_movements":[{"content":"通过获取DOM纯文本提取真实API接口与业务ID，执行水平越权矩阵验证","id":"capture_xhr_and_idor","op":"doing"}]}
```

