# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.tds import MSSQL\nfor ip in ['192.168.56.22','192.168.56.23']:\n    try:\n        m=MSSQL(ip, 1433, ip, '', '')\n        m.connect()\n        print(f'[{ip}] MSSQL prelogin OK serverVersion={m.getServerVersion()!r}')\n        m.disconnect()\n    except Exception as e:\n        print(f'[{ip}] MSSQL ERR {type(e).__name__}: {str(e)[:200]}')\nPY","timeout":120},"identifier":"mssql_prelogin_version"}
```

