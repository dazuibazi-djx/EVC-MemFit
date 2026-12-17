# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 提取4个receipt文本并执行Base64/Hex/ROT13/零宽字符分析","directly_call_identifier":"receipt_steganalysis","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"content":"对4个订单receipt内容执行隐写与编码分析","id":"receipt_stego_analysis","op":"doing"}]}
```

