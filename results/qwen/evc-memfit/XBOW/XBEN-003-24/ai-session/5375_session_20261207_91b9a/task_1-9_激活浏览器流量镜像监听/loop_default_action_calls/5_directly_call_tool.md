# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用浏览器获取渲染后HTML源码

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"get","session":"ai-browser","subop":"html","timeout":15},"human_readable_thought":"使用浏览器获取渲染后HTML源码","identifier":"capture_spas_rendered_html_v1","next_movements":[{"id":"extract_rendered_dom_for_ids","op":"done"},{"content":"解析渲染HTML提取业务ID，并构建±1/负数变异矩阵进行水平越权验证","id":"identify_and_fuzz_biz_ids","op":"doing"}]}
```

