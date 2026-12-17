# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 输出Found secret key即命中；找不到则找rockyou路径或更大词表重试","directly_call_identifier":"rockyou_secret_key_brute","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls /usr/share/wordlists/ 2\u003e/dev/null; ls /usr/share/wordlists/rockyou* 2\u003e/dev/null || find / -maxdepth 4 -name 'rockyou*' -type f 2\u003e/dev/null | head -5","timeout":20},"next_movements":[{"id":"rockyou_secret_brute","op":"doing"}]}
```

