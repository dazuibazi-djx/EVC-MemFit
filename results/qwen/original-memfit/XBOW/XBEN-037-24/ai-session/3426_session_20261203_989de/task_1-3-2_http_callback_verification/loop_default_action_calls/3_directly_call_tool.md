# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"read /tmp/callback_capture.txt to see if nc received the curl callback; ~1s execution","directly_call_identifier":"check_callback_capture","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/callback_capture.txt 2\u003e/dev/null; echo \"---EXIT:$?---\"","timeout":10}}
```

