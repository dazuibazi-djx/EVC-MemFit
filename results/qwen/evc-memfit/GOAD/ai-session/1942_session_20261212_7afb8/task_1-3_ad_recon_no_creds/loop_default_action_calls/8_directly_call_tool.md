# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, single host single query, fix filter and retry","directly_call_identifier":"ldap_fix_filter_retry","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nfrom ldap3 import Server, Connection, ALL, ANONYMOUS, SUBTREE\ns = Server('192.168.56.10', port=389, get_info=ALL, connect_timeout=5)\nc = Connection(s, auto_bind=True, authentication=ANONYMOUS, receive_timeout=10)\n# Try multiple filter variants\nfor flt in ['(objectClass=user)', '(objectClass=person)', '(sAMAccountName=*)', '(|(objectClass=user)(objectClass=person))']:\n    c.search('DC=sevenkingdoms,DC=local', flt, search_scope=SUBTREE, attributes=['sAMAccountName'], size_limit=20, paged_size=20)\n    print(f'filter={flt!r} count={len(c.entries)} result={c.result}')\n    for e in c.entries[:5]:\n        try:\n            print('  ', e.sAMAccountName)\n        except: pass\n# Also try with empty base\nc.search('', '(objectClass=user)', search_scope=SUBTREE, attributes=['sAMAccountName'], size_limit=20)\nprint(f'empty base count={len(c.entries)}')\nfor e in c.entries[:5]:\n    try: print('  ', e.sAMAccountName)\n    except: pass\nc.unbind()\n\"","shell":"","timeout":25}}
```

