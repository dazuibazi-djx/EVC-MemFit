# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用jwt_analyze对auth_token执行扩展弱密钥爆破

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若未命中则转向bash调用hashcat/jwt_tool进行RS256-\u003eHS256混淆攻击","directly_call_tool_name":"jwt_analyze","directly_call_tool_params":{"check-weak-keys":"yes","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs"},"human_readable_thought":"使用jwt_analyze对auth_token执行扩展弱密钥爆破","identifier":"jwt_extended_weak_key_brute","next_movements":[{"content":"尝试RS256-\u003eHS256算法混淆攻击：用公钥作为HS256密钥签名篡改后的JWT","id":"jwt_rs256_hs256_confusion","op":"add"}]}
```

