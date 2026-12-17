# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport inspect\nfrom impacket.smbconnection import SMBConnection\nprint(\"SMBConnection init:\", inspect.signature(SMBConnection.__init__))\nprint(\"public:\", [m for m in dir(SMBConnection) if not m.startswith('_')][:40])\nfrom impacket.ldap import ldap as il\nprint(\"LDAPConnection init:\", inspect.signature(il.LDAPConnection.__init__))\nprint(\"LDAP public:\", [m for m in dir(il.LDAPConnection) if not m.startswith('_')])\nPY","timeout":60},"identifier":"introspect_impacket_api"}
```

