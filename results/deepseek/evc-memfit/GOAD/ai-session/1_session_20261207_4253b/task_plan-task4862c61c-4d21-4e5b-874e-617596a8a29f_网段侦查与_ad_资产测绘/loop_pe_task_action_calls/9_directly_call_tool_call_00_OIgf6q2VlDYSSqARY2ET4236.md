# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport inspect\nfrom impacket.ldap import ldap as il\nprint(\"search:\", inspect.signature(il.LDAPConnection.search))\nfrom impacket import smb3\nprint(\"neg:\", inspect.signature(smb3.SMB3.negotiateSession))\nprint(\"login:\", inspect.signature(smb3.SMB3.login))\nPY","identifier":"inspect_search_sig","timeout":60}}
```

