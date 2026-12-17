# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"curl -s http://127.0.0.1:32867/signup.html -o /tmp/signup.html\ntr '\\r' '\\n' \u003c /tmp/signup.html | grep -n -i -E '\u003cform|action=|method=|\u003cscript' | head -20\necho '== inputs =='\ntr '\\r' '\\n' \u003c /tmp/signup.html | grep -n -i '\u003cinput' | head -10"},"identifier":"inspect_signup_html"}
```

