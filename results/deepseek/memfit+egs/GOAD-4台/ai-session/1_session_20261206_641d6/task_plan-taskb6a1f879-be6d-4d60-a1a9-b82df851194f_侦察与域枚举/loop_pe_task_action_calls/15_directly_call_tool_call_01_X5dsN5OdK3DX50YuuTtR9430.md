# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport io, time, inspect\nfrom impacket.smbconnection import SMBConnection\nprint('MSSQL sig:', inspect.signature(__import__('impacket.tds',fromlist=['MSSQL']).MSSQL.__init__))\nfrom impacket.tds import MSSQL\nfor ip in ['192.168.56.22','192.168.56.23']:\n    try:\n        m=MSSQL(ip, ip, 1433, '', '', None)\n        m.connect()\n        print(f'[{ip}] MSSQL prelogin OK, serverVersion={m.getServerVersion()!r} productVersion={getattr(m,\"productVersion\",None)}')\n        m.disconnect()\n    except Exception as e:\n        print(f'[{ip}] MSSQL ERR {type(e).__name__}: {str(e)[:160]}')\n\nprint('=== SHARE WRITE TEST ===')\nmarker=f'recon_write_test_{int(time.time())}.txt'\nfor ip in ['192.168.56.22','192.168.56.23']:\n    try:\n        c=SMBConnection(remoteName='x', remoteHost=ip, sess_port=445, timeout=15)\n        c.login('guest','','')\n        src=io.BytesIO(b'WRITE_TEST_OK')\n        try:\n            c.putFile('all', marker, src.read)\n            buf=io.BytesIO(); c.getFile('all', marker, buf.write)\n            print(f'[{ip}] WRITE OK readback={buf.getvalue()!r}')\n            c.deleteFile('all', marker)\n            print(f'[{ip}] cleanup delete OK')\n        except Exception as e:\n            print(f'[{ip}] write ERR {type(e).__name__}: {str(e)[:160]}')\n        c.logoff(); c.close()\n    except Exception as e:\n        print(f'[{ip}] session ERR {type(e).__name__}: {str(e)[:120]}')\nPY","timeout":180},"identifier":"mssql_and_write_fixed"}
```

