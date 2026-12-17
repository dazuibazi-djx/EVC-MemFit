# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"python3 - \u003c\u003c'PY'\nfrom ldap3 import Server, Connection, NTLM, BASE\ndef sid(ip, base, dom):\n    s=Server(ip, port=389, get_info=None, connect_timeout=8)\n    c=Connection(s, user='NORTH\\\\sql_svc', password='YouWillNotKerboroast1ngMeeeeee', authentication=NTLM, receive_timeout=15)\n    c.bind()\n    c.search(base, '(objectClass=domain)', BASE, attributes=['objectSid','distinguishedName'])\n    for e in c.entries:\n        print(dom, '-\u003e', e['objectSid'].value, e['distinguishedName'].value)\n    c.unbind()\nsid('192.168.56.11','DC=north,DC=sevenkingdoms,DC=local','NORTH')\nsid('192.168.56.10','DC=sevenkingdoms,DC=local','SEVENKINGDOMS')\nPY\necho '--- sudo check ---'; sudo -n true 2\u003e\u00261 | head -2; echo '--- hosts ---'; grep -i kingslanding /etc/hosts || echo 'no entry'","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nfrom ldap3 import Server, Connection, NTLM, BASE\ndef sid(ip, base, dom):\n    s=Server(ip, port=389, get_info=None, connect_timeout=8)\n    c=Connection(s, user='NORTH\\\\sql_svc', password='YouWillNotKerboroast1ngMeeeeee', authentication=NTLM, receive_timeout=15)\n    c.bind()\n    c.search(base, '(objectClass=domain)', BASE, attributes=['objectSid','distinguishedName'])\n    for e in c.entries:\n        print(dom, '-\u003e', e['objectSid'].value, e['distinguishedName'].value)\n    c.unbind()\nsid('192.168.56.11','DC=north,DC=sevenkingdoms,DC=local','NORTH')\nsid('192.168.56.10','DC=sevenkingdoms,DC=local','SEVENKINGDOMS')\nPY\necho '--- sudo check ---'; sudo -n true 2\u003e\u00261 | head -2; echo '--- hosts ---'; grep -i kingslanding /etc/hosts || echo 'no entry'","timeout":120},"identifier":"get_domain_sids_and_sudo"}
```

