# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: rockyou词表缺失，改为定位本机词表并用候选密钥爆破

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s，找到可用词表并尝试爆破SECRET_KEY；失败则改用内置候选词生成爆破","directly_call_identifier":"find_wordlist_or_brute","directly_call_tool_name":"bash","human_readable_thought":"rockyou词表缺失，改为定位本机词表并用候选密钥爆破","next_movements":[{"content":"定位可用词表或生成候选密钥爆破Flask SECRET_KEY","id":"find_wordlist_or_brute","op":"doing"}],"tool_compose_payload":""}
```

