# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查两个监听端是否收到目标回连数据","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"echo '--- http 8888 ---'; ls -l /tmp/loot_8888.txt 2\u003e/dev/null; cat /tmp/loot_8888.txt 2\u003e/dev/null; echo; echo '--- raw 8889 ---'; ls -l /tmp/raw_8889.txt 2\u003e/dev/null; cat /tmp/raw_8889.txt 2\u003e/dev/null; echo; echo '--- srv logs ---'; tail -5 /tmp/loot_srv.log /tmp/raw_srv.log 2\u003e/dev/null","timeout":15},"identifier":"check_loot_files"}
```

