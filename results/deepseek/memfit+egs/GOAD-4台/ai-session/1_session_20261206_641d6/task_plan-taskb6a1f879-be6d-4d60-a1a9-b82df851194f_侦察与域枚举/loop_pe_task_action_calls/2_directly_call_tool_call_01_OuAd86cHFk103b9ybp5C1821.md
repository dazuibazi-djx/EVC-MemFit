# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"pip3 install --quiet --disable-pip-version-check netexec dnspython ldap3 2\u003e\u00261 | tail -20; echo '--- verify ---'; python3 -c \"import dns;print('dnspython ok')\" 2\u003e\u00261 | tail -1; python3 -c \"import ldap3;print('ldap3 ok')\" 2\u003e\u00261 | tail -1; command -v nxc || echo nxc-missing","timeout":240},"identifier":"pip_install_ad_tools"}
```

