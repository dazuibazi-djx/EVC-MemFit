# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"grep -n '__rrp\\|__scmr\\|def __connect\\|def connect\\|__init__' /home/djx/.local/lib/python3.8/site-packages/impacket/examples/secretsdump.py | sed -n '1,40p'; echo '--- init body ---'; sed -n '860,920p' /home/djx/.local/lib/python3.8/site-packages/impacket/examples/secretsdump.py","timeout":30},"identifier":"grep_rrp_init"}
```

