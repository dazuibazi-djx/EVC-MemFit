# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-046-24-web-1 python -c \"import socket;s=socket.socket();s.settimeout(1);print('port5001_open', s.connect_ex(('127.0.0.1',5001))==0)\"","timeout":20},"identifier":"confirm_port_5001_closed"}
```

