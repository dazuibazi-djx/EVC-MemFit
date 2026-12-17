# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/pp_3.txt; B=http://127.0.0.1:32823\ncurl -s -b $J -i \"$B/accounts/home/?name=zzz\" | head -12\ncurl -s -b $J -i \"$B/accounts/home/?q=zzz\" | head -8\n# try POST home with name\ncurl -s -b $J -d 'name={{7*7}}' \"$B/accounts/home/\" -o /tmp/pn.out -w 'post: %{http_code}\\n'; grep -o 'Welcome, [^\u003c]*' /tmp/pn.out | head -2"},"identifier":"home_name_param_redirect"}
```

