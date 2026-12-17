# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/pp_3.txt; B=http://127.0.0.1:32823\nfor q in 'search={{7*7}}' 'q={{7*7}}' 'query={{7*7}}' 's={{7*7}}' 'search=%7B%7B7%2A7%7D%7D'; do\n  curl -s -b $J \"$B/accounts/home/?$q\" -o /tmp/sq.html -w \"$q -\u003e %{http_code} \"; grep -c '{{7\\*7}}\\|49' /tmp/sq.html\ndone\necho '--- render query param echo check ---'\ncurl -s -b $J \"$B/accounts/home/?search=zzz\" -o /tmp/sq2.html; grep -n 'zzz' /tmp/sq2.html | head -3"},"identifier":"search_param_test"}
```

