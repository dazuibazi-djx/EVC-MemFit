# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/rA.txt; B=http://127.0.0.1:32823\ncurl -s -b $J -c $J -L $B/accounts/home/ -o /tmp/kh.html\ndiff \u003c(curl -s -L $B/accounts/home/) /tmp/kh.html | head -40\n# also try query params on home\ncurl -s -b $J \"$B/accounts/home/?q={{7*7}}\" -o /tmp/kq.html -w 'q:%{http_code}\\n'; grep -o 'Welcome, [^\u003c]*\\|49' /tmp/kq.html | head -3"},"identifier":"premium_home_links"}
```

