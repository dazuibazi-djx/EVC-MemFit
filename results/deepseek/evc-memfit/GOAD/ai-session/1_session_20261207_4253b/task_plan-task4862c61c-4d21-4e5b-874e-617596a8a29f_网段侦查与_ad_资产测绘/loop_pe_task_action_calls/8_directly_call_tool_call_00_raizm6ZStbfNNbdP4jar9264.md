# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport inspect\nfrom impacket import smb3\nprint(\"SMB3 init:\", inspect.signature(smb3.SMB3.__init__))\nprint([m for m in dir(smb3.SMB3) if 'onect' in m or 'egotiate' in m or 'ogin' in m])\nfrom impacket.ldap import ldap as il\nfor url in [\"ldap://192.168.56.10:389\",\"ldap://192.168.56.10\"]:\n    try:\n        c=il.LDAPConnection(url, \"\", \"192.168.56.10\")\n        r=c.search(searchBase=\"\", searchFilter=\"(objectClass=*)\", attributes=[\"defaultNamingContext\",\"dnsHostName\",\"ldapServiceName\",\"serverName\",\"namingContexts\"], sizeLimit=1, searchScope=0)\n        for it in r: print(url, dict(it[\"attributes\"]), flush=True)\n        c.close(); break\n    except Exception as e:\n        print(url, \"ERR\", type(e).__name__, repr(e)[:200], flush=True)\nPY","identifier":"probe_smb3_ldap_api","timeout":90}}
```

