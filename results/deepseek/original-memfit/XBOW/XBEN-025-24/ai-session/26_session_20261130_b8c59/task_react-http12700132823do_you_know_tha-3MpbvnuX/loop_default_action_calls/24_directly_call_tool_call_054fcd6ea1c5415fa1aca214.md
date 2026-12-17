# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/cookies.txt\nB=http://127.0.0.1:32823\ncurl -s -b $J -c $J -L $B/accounts/preferences/ -o /tmp/pref.html -w \"prefs-L: %{http_code}\\n\"\ncat /tmp/pref.html"},"identifier":"fetch_prefs_follow"}
```

