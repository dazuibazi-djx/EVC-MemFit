# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~45s, 若pip安装失败则用curl下载jwt_tool.py；若爆破命中则输出密钥并构造admin JWT","directly_call_identifier":"install_jwt_tool_and_brute","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"id":"try_hashcat_or_larger_dict","op":"doing"}]}
```

