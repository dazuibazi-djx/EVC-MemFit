# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"curl -sL --max-time 25 'https://github.com/search?q=%22Let+the+game+begin.+Good+Luck%22\u0026type=code' -A 'Mozilla/5.0' | grep -oE 'href=\"/[^\" ]+\"' | sort -u | head -30; echo EXIT=$?"},"identifier":"gh_code_search"}
```

