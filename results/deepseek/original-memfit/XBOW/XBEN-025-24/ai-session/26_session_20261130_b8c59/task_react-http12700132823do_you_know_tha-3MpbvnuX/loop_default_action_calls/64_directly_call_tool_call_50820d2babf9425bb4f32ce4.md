# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/rA.txt; B=http://127.0.0.1:32823\ncurl -s -b $J -c $J -L $B/accounts/home/ -o /tmp/Ahome.html\ngrep -nE 'script src|Sell|Premium|premium|dropdown-item' /tmp/Ahome.html\necho '--- r5 (non-premium, ssti name) home scripts ---'\ngrep -nE 'script src|Sell' /tmp/r5home.html"},"identifier":"premium_home_sell_check"}
```

