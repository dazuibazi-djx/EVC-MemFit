# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom ldap3 import Server, Connection, ALL\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:\n    print('='*20, ip)\n    try:\n        s=Server(ip, port=389, get_info=ALL, connect_timeout=8)\n        c=Connection(s, auto_bind=True, receive_timeout=8)\n        info=s.info\n        print('vendor:', getattr(info,'vendor_name',None), getattr(info,'vendor_version',None))\n        for k in ['dnsHostName','defaultNamingContext','rootDomainNamingContext','configurationNamingContext','schemaNamingContext','ldapServiceName','supportedLDAPVersion','serverName','namingContexts','supportedSASLMechanisms']:\n            print(f'  {k}: {getattr(info, k, None)}')\n        print('  anonymous_bind: OK')\n        c.unbind()\n    except Exception as e:\n        print('  ERROR', type(e).__name__, e)\nPY","timeout":90},"identifier":"ldap_rootdse_probe"}
```

