# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 单域控ldap3 anonymous抓domainSid+前10个sAMAccountName","directly_call_identifier":"ldap_anonymous_sid_users_one_dc","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nfrom ldap3 import Server, Connection, ALL, ANONYMOUS, SUBTREE\ns = Server('192.168.56.10', port=389, get_info=ALL, connect_timeout=5)\nc = Connection(s, auto_bind=True, authentication=ANONYMOUS, receive_timeout=10)\nprint('bind_result:', c.result, 'bound:', c.bound)\n# domainSid\nc.search('DC=sevenkingdoms,DC=local', '(objectClass=domain)', search_scope='BASE', attributes=['objectSid','objectGUID','distinguishedName'])\nfor e in c.entries:\n    print('domain:', e.distinguishedName, 'objectSid:', e.objectSid, 'objectGUID:', e.objectGUID)\n# users first 15 with key attrs\nc.search('DC=sevenkingdoms,DC=local', '(\u0026(objectClass=user)(objectCategory=person))', search_scope=SUBTREE, attributes=['sAMAccountName','userPrincipalName','servicePrincipalName','userAccountControl','adminCount','lastLogonTimestamp'], size_limit=15, paged_size=15)\nprint('user_count:', len(c.entries))\nfor u in c.entries[:15]:\n    sam = str(u.sAMAccountName) if 'sAMAccountName' in u else ''\n    upn = str(u.userPrincipalName) if 'userPrincipalName' in u else ''\n    uac = str(u.userAccountControl) if 'userAccountControl' in u else ''\n    spns = str(u.servicePrincipalName) if 'servicePrincipalName' in u and u.servicePrincipalName else ''\n    adm = '1' if (hasattr(u,'adminCount') and u.adminCount and str(u.adminCount)=='1') else '0'\n    dontreq = ' DONT_REQ_PREAUTH' if (uac and (int(uac) \u0026 0x400000)) else ''\n    spnmark = ' *SPN*' if spns else ''\n    print(f'  {sam:30s} UPN={upn:45s} uac={uac:\u003e10} admin={adm}{dontreq}{spnmark} spn={spns[:50]}')\nc.unbind()\n\"\n","shell":"","timeout":20}}
```

