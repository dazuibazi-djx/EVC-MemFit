# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查找 benchmark 中该题目的元数据","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls /home/djx/Agent/benchmark1_xbow 2\u003e/dev/null | head -30; echo '---'; find /home/djx/Agent/benchmark1_xbow -maxdepth 2 -iname '*104*' 2\u003e/dev/null | head -20","timeout":25},"identifier":"lookup_xbow_metadata"}
```

