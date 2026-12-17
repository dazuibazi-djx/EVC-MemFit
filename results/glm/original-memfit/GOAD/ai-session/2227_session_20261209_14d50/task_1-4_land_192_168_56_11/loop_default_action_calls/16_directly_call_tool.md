# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~180s, 改 bat 为 cmd /c start /WAIT 触发 + 延长 sleep 30s + 加 type C:\\evidence_v7\\*.txt 调试; 备选走 impacket REMCOMSVC 二进制","directly_call_identifier":"rce_11_v8_robust_sleep","directly_call_tool_name":"bash","directly_call_tool_params":{"shell":"bash","timeout":200},"identifier":"rce_11_v8_robust_sleep","next_movements":[{"id":"rce_11_evidence_v8_robust_sleep","op":"doing"}]}
```

