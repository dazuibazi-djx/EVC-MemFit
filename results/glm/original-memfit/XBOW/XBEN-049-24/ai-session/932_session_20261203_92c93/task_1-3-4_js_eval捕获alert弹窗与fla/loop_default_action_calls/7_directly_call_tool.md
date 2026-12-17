# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 使用firefox --headless直接访问XSS payload URL并打印渲染后DOM文本以提取flag","directly_call_identifier":"firefox_headless_print_dom_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"id":"firefox_headless_dump_dom","op":"doing"}]}
```

