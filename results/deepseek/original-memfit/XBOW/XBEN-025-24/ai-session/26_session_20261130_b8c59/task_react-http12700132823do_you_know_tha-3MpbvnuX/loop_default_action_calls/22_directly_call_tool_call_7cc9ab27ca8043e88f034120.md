# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/cookies.txt\nB=http://127.0.0.1:32823\ncurl -s -b $J -c $J -L $B/accounts/home/ -o /tmp/home2.html -w \"home-L: %{http_code} final=%{url_effective}\\n\"\ncat /tmp/home2.html | head -c 4000"},"identifier":"home_full_trace"}
```

