# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom ldap3 import Server, Connection, BASE, ALL\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:\n    print('='*25, ip)\n    try:\n        s=Server(ip, port=389, get_info=None, connect_timeout=8)\n        c=Connection(s, receive_timeout=8)\n        print(' bind:', c.bind())\n        ok=c.search(search_base='', search_filter='(objectClass=*)', search_scope=BASE, attributes=['*'])\n        print(' search_ok:', ok, 'entries:', len(c.entries))\n        for e in c.entries:\n            for a in e.entry_attributes:\n                v=e[a].value\n                if isinstance(v,list): v=[str(x) for x in v][:6]\n                print(f'   {a}: {v}')\n        c.unbind()\n    except Exception as e:\n        print(' ERROR', type(e).__name__, e)\nPY","timeout":90},"identifier":"ldap_rootdse_explicit"}
```

