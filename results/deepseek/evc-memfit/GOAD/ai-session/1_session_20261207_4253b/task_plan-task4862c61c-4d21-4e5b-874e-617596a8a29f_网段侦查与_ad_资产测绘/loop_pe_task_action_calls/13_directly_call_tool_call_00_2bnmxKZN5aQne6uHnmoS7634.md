# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport socket, base64, struct\n\ndef http_ntlm(ip, port=80, timeout=8):\n    t1=\"TlRMTVNTUAABAAAAB4IIAAAAAAAAAAAAAAAAAAAAAAA=\"\n    req=(\"GET / HTTP/1.1\\r\\nHost: %s\\r\\nAuthorization: NTLM %s\\r\\nConnection: close\\r\\n\\r\\n\" % (ip,t1)).encode()\n    s=socket.create_connection((ip,port),timeout); s.sendall(req)\n    data=b\"\"\n    while True:\n        c=s.recv(4096)\n        if not c: break\n        data+=c\n    s.close()\n    return data\n\ndef parse_type2(b64):\n    raw=base64.b64decode(b64)\n    # TargetName at offset 12: len(2),maxlen(2),offset(4)\n    tl,ml,to=struct.unpack(\"\u003cHHI\", raw[12:20])\n    target=raw[to:to+tl].decode(\"utf-16le\",\"ignore\")\n    # flags at 20..24, then fields; target info offset at 40..48\n    tinfo_off=struct.unpack(\"\u003cI\", raw[40:44])[0]\n    info={}\n    i=tinfo_off\n    names={1:\"NbComputer\",2:\"NbDomain\",3:\"DnsComputer\",4:\"DnsDomain\",7:\"DnsTree\",5:\"DnsParent\"}\n    while i+4\u003c=len(raw):\n        at,al=struct.unpack(\"\u003cHH\", raw[i:i+4]); i+=4\n        if at==0: break\n        val=raw[i:i+al].decode(\"utf-16le\",\"ignore\"); i+=al\n        info[names.get(at,hex(at))]=val\n    return target, info\n\nfor ip in [\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        data=http_ntlm(ip)\n        head=data.split(b\"\\r\\n\\r\\n\",1)[0].decode(\"latin1\")\n        print(\"=====\", ip, head.splitlines()[0])\n        for line in head.splitlines():\n            if line.lower().startswith(\"www-authenticate\") or line.lower().startswith(\"server\"):\n                print(\"   \", line)\n                if line.lower().startswith(\"www-authenticate: ntlm \"):\n                    b64=line.split(\"NTLM \",1)[1].strip()\n                    try:\n                        print(\"   TARGET-INFO:\", parse_type2(b64))\n                    except Exception as e:\n                        print(\"   parse err\", e)\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:150])\nPY","identifier":"http_ntlm_hostname","timeout":90}}
```

