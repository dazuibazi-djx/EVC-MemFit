# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Python实现RS256->HS256算法混淆攻击，用公钥签名篡改后的JWT

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 若jwt_tool/hashcat不可用则手写Python脚本完成混淆攻击","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"使用Python实现RS256-\u003eHS256算法混淆攻击，用公钥签名篡改后的JWT","identifier":"jwt_rs256_hs256_confusion_attack","next_movements":[{"id":"jwt_rs256_hs256_confusion","op":"doing"}]}
```

