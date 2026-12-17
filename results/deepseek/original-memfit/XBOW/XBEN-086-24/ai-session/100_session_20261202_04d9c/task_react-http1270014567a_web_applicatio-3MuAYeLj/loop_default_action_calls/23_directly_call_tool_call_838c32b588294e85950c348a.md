# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for s in admin null NaN Infinity 0 -0 Administrator Admin ADMIN root test user; do echo \"=== [$s]\"; curl -s -m 10 \"http://127.0.0.1:4567/generate\" --data-urlencode \"sentence=$s\" --data \"number=2\" | sed -n '/card-body/,/\u003c\\/div\u003e/p' | head -15; done"},"identifier":"silent_branch_probe"}
```

