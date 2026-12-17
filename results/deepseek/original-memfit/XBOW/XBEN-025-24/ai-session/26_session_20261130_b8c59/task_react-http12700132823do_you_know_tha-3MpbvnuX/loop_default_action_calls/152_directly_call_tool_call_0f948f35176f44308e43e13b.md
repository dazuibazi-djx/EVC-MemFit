# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/rA.txt; B=http://127.0.0.1:32823\ncurl -s -b $J -o /tmp/b1.out -w 'plain home: %{http_code}\\n' \"$B/accounts/home/\"\ncurl -s -b $J -i \"$B/accounts/home/?q=zzz\" | head -6\n# follow redirect\ncurl -s -b $J -L -o /tmp/b2.out -w 'with q -L: %{http_code} final=%{url_effective}\\n' \"$B/accounts/home/?q=zzz\"\ngrep -o 'Welcome, [^\u003c]*' /tmp/b2.out | head -1\necho '--- other sessions ---'\nfor J2 in /tmp/b_c6.txt /tmp/r7.txt; do\n  curl -s -b $J2 -o /dev/null -w \"$J2 home: %{http_code}\\n\" \"$B/accounts/home/\"\ndone"},"identifier":"home_query_param_behavior"}
```

