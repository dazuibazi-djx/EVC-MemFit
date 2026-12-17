# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"grep -o -E '[\\\"\\x27][^\\\"\\x27]{1,60}\\.php[^\\\"\\x27]{0,60}[\\\"\\x27]' /tmp/bundle.js | sort -u | head -20\necho '== XMLHttpRequest context =='\ngrep -o -E '.{200}XMLHttpRequest.{400}' /tmp/bundle.js | head -3"},"identifier":"grep_bundle_php"}
```

