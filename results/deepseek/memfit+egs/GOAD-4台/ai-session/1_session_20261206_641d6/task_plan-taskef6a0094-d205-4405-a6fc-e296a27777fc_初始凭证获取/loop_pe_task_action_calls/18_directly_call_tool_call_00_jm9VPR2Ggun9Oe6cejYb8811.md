# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"cd /tmp \u0026\u0026 secretsdump.py -sam sam.hive -system system.hive -security security.hive LOCAL \u003e /tmp/sd.txt 2\u003e\u00261; python3 - \u003c\u003c'PY'\ndata=open('/tmp/sd.txt','rb').read().decode('utf-8','replace')\nfor line in data.splitlines():\n    line=line.replace('\\x00','')\n    if line.strip():\n        print(line[:400])\nPY","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 secretsdump.py -sam sam.hive -system system.hive -security security.hive LOCAL \u003e /tmp/sd.txt 2\u003e\u00261; python3 - \u003c\u003c'PY'\ndata=open('/tmp/sd.txt','rb').read().decode('utf-8','replace')\nfor line in data.splitlines():\n    line=line.replace('\\x00','')\n    if line.strip():\n        print(line[:400])\nPY","timeout":180},"identifier":"secretsdump_full_output"}
```

