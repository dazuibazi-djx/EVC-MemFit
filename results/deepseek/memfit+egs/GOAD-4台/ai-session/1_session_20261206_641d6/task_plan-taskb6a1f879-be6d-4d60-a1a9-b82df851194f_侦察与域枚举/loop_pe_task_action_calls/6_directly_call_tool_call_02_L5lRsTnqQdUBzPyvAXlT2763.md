# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom ldap3 import Server, Connection, BASE, SUBTREE, ALL_ATTRIBUTES\nDCs={'192.168.56.10':'DC=sevenkingdoms,DC=local','192.168.56.11':'DC=north,DC=sevenkingdoms,DC=local','192.168.56.12':'DC=essos,DC=local'}\npwattrs=['minPwdLength','pwdHistoryLength','pwdProperties','lockoutThreshold','lockoutDuration','maxPwdAge','minPwdAge','msDS-MaximumPasswordAge','msDS-MinimumPasswordAge','msDS-LockoutThreshold','msDS-LockoutObservationWindow','msDS-PasswordComplexityEnabled','msDS-PasswordHistoryLength','msDS-PasswordReversibleEncryptionEnabled']\nfor ip,base in DCs.items():\n    print('='*25, ip, base)\n    try:\n        s=Server(ip, port=389, get_info=None, connect_timeout=8)\n        c=Connection(s, receive_timeout=10)\n        c.bind()\n        print('  -- domain object pwd policy --')\n        c.search(search_base=base, search_filter='(objectClass=domain)', search_scope=BASE, attributes=pwattrs)\n        if not c.entries: print('    (no entry / denied)')\n        for e in c.entries:\n            for a in pwattrs:\n                if a in e.entry_attributes:\n                    print(f'    {a}: {e[a].value}')\n        print('  -- anonymous user enumeration --')\n        ok=c.search(search_base=base, search_filter='(\u0026(objectCategory=person)(objectClass=user))', search_scope=SUBTREE, attributes=['sAMAccountName','userAccountControl'], size_limit=15)\n        print('    search_ok=',ok,'count=',len(c.entries),'result=',c.result.get('description'))\n        for e in c.entries[:15]:\n            print('     ', e['sAMAccountName'].value, 'UAC=', e['userAccountControl'].value if 'userAccountControl' in e.entry_attributes else None)\n        c.unbind()\n    except Exception as e:\n        print('  ERROR', type(e).__name__, e)\nPY","timeout":120},"identifier":"ldap_anon_enum_policy"}
```

