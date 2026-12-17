# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"随后连续读取 api/get 多次观察改写","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for i in 1 2 3 4 5 6; do echo \"[$i] $(curl -s 'http://127.0.0.1:32887/api/get')\"; sleep 1; done","timeout":20},"identifier":"poll_api_get"}
```

