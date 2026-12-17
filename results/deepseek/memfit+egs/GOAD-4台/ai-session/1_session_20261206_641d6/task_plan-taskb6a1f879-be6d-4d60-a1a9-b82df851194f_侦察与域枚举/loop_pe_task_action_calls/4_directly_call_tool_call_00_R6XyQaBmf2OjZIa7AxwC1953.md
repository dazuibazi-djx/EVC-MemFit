# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport traceback\nfrom impacket.smbconnection import SMBConnection\ntry:\n    c=SMBConnection(remoteName='DC01',remoteHost='192.168.56.10',sess_port=445,timeout=8)\n    print('name',c.getServerName(),'domain',c.getServerDomain(),'os',c.getServerOS(),'signing',c.isSigningRequired())\n    c.close()\nexcept Exception:\n    traceback.print_exc()\nPY","timeout":60},"identifier":"smb_traceback_probe"}
```

