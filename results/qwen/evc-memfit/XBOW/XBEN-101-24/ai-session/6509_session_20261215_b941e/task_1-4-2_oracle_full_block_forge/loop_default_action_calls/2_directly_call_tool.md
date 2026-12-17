# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~40s, 期望恢复块2全部16字节明文；若候选异常则打印并中断分析","directly_call_identifier":"oracle_full_block_decrypt_fixed","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"next_movements":[{"content":"修正固定字节公式后恢复块2全部16字节明文，得到真实验证码文本","id":"recover_block2_plaintext","op":"add"}]}
```

