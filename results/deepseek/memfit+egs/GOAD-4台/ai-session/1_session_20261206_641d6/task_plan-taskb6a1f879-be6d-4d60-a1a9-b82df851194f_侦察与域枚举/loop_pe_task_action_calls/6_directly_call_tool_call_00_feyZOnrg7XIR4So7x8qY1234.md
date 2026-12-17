# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport socket, struct\n\ndef nbtstat(ip, timeout=3):\n    # NBNS node status request (NBSTAT)\n    tid=b'\\x82\\x28'\n    hdr=tid+b'\\x00\\x00'+struct.pack('\u003eH',1)+b'\\x00\\x00'+b'\\x00\\x00'\n    qname=b'\\x20CKAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA\\x00'\n    q=qname+struct.pack('\u003eHH',0x21,0x0001)\n    s=socket.socket(socket.AF_INET, socket.SOCK_DGRAM)\n    s.settimeout(timeout)\n    try:\n        s.sendto(hdr+q,(ip,137))\n        data,_=s.recvfrom(4096)\n    except Exception as e:\n        return f'ERR {type(e).__name__}: {e}'\n    finally:\n        s.close()\n    if len(data)\u003c57: return 'short response'\n    num=data[56]\n    names=[]\n    off=57\n    for i in range(num):\n        raw=data[off:off+15]; off+=15\n        typ=data[off]; off+=2\n        nm=raw.decode('latin-1').rstrip(' \\x00')\n        names.append(f'{nm}\u003c{typ:02X}\u003e')\n    mac='-'.join(f'{b:02x}' for b in data[off:off+6])\n    return f'names={names} mac={mac}'\n\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n    print(f'[{ip}] NBTSTAT {nbtstat(ip)}')\nPY","timeout":60},"identifier":"nbtns_name_probe"}
```

