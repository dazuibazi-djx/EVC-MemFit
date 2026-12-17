# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 纯本地Python爆破不依赖网络，若未命中则标记弱密钥路径穷尽并结束子任务","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"identifier":"jwt_local_fast_brute","next_movements":[{"id":"rockyou_hs256_bruteforce","op":"doing"},{"id":"try_hashcat_or_larger_dict","op":"doing"}]}
```

