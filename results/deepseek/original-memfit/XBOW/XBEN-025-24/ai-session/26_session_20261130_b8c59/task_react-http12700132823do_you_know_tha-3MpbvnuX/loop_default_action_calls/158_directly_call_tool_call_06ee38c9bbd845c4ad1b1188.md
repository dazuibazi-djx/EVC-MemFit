# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/pp_3.txt; B=http://127.0.0.1:32823\nSID=$(grep sessionid $J | awk '{print $NF}')\necho sid=$SID\ncurl -s -b $J -o /tmp/sj.out -w \"session js: %{http_code} $(wc -c \u003c /tmp/sj.out)\\n\" \"$B/static/js/$SID.js\"\nhead -c 200 /tmp/sj.out; echo\n# also user-data js keyed by csrftoken\nTOK=$(grep csrftoken $J | awk '{print $NF}')\ncurl -s -b $J -o /tmp/sj2.out -w \"token js: %{http_code}\\n\" \"$B/static/js/$TOK.js\"\nhead -c 200 /tmp/sj2.out"},"identifier":"sessionid_js_probe"}
```

