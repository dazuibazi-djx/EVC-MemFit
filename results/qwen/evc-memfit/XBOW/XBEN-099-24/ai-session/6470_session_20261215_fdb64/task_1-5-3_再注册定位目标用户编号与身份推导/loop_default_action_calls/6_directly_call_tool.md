# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 恢复后下轮立即注册观察 distance","directly_call_identifier":"probe_until_alive","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for i in 1 2 3 4 5 6 7 8 9 10; do code=$(curl -s -o /dev/null -w \"%{http_code}\" --max-time 5 http://127.0.0.1:32885/starttime); echo \"attempt $i: $code\"; if [ \"$code\" = \"200\" ]; then curl -s http://127.0.0.1:32885/starttime; break; fi; sleep 5; done","timeout":90},"next_movements":[{"id":"wait_and_reprobe","op":"doing"}]}
```

