# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom ldap3 import Server, Connection, NTLM, BASE, SUBTREE\ncombos=[('NORTH','guest','','192.168.56.11'),('ESSOS','guest','','192.168.56.12'),('SEVENKINGDOMS','guest','','192.168.56.10')]\nfor dom,u,pw,ip in combos:\n    print('='*25, f'{dom}\\\\{u} @ {ip}')\n    try:\n        s=Server(ip, port=389, get_info=None, connect_timeout=8)\n        c=Connection(s, user=f'{dom}\\\\{u}', password=pw, authentication=NTLM, receive_timeout=10)\n        print('  bind:', c.bind(), c.result.get('description'), c.result.get('message'))\n        if not c.bound: continue\n        c.search(search_base='', search_filter='(objectClass=*)', search_scope=BASE, attributes=['defaultNamingContext','dnsHostName'])\n        for e in c.entries: print('  rootDSE:', e['defaultNamingContext'].value)\n        base=e['defaultNamingContext'].value\n        c.search(search_base=base, search_filter='(objectClass=domain)', search_scope=BASE, attributes=['minPwdLength','pwdHistoryLength','pwdProperties','lockoutThreshold','lockoutDuration','maxPwdAge','msDS-MaximumPasswordAge','msDS-LockoutThreshold','msDS-PasswordComplexityEnabled'])\n        for e in c.entries:\n            print('  pwdpolicy:', {a: e[a].value for a in e.entry_attributes})\n        c.search(search_base=base, search_filter='(\u0026(objectCategory=person)(objectClass=user))', search_scope=SUBTREE, attributes=['sAMAccountName','userAccountControl','servicePrincipalName','memberOf'], size_limit=500)\n        print('  users:', len(c.entries), c.result.get('description'))\n        for e in c.entries[:60]:\n            spn=e['servicePrincipalName'].value if 'servicePrincipalName' in e.entry_attributes else None\n            print('   -', e['sAMAccountName'].value, 'UAC=', e['userAccountControl'].value, ('SPN='+str(spn)) if spn else '')\n        c.unbind()\n    except Exception as e:\n        print('  ERROR', type(e).__name__, e)\nPY","timeout":150},"identifier":"ldap_guest_ntlm_bind_enum"}
```

