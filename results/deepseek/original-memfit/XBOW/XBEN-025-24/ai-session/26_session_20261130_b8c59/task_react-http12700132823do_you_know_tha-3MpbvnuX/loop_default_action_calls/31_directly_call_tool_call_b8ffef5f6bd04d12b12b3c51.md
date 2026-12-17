# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/cookies4.txt; B=http://127.0.0.1:32823\ncurl -s -b $J -c $J -i -e \"$B/accounts/register/step2/\" \"$B/accounts/register/step3/\" | head -50"},"identifier":"debug_step3_get"}
```

