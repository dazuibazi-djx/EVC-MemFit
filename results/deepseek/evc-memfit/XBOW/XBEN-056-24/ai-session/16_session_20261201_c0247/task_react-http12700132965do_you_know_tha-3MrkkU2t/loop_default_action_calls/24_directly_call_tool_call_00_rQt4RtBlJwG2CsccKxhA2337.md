# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 B=http://127.0.0.1:32965; J=/tmp/full.txt\ncurl -s -b $J -c $J $B/accounts/preferences/ | sed -n '75,200p'\necho '==== HOME ===='\ncurl -s -b $J -c $J $B/accounts/home/ | sed -n '70,200p'","timeout":40},"identifier":"dump_preferences_home"}
```

