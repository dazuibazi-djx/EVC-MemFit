# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s,单主机WinRM 5985 NTLMSSP Type-2捕获","directly_call_identifier":"winrm_ntlm_single_host","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PYEOF'\nimport socket, re, base64, struct\n\ndef ntlm_parse(b64):\n    try: c = base64.b64decode(b64)\n    except: return None\n    if len(c) \u003c 32 or c[:8] != b'NTLMSSP\\x00': return None\n    msg = c[8]\n    if msg != 2: return {'type': msg}\n    tn_len = struct.unpack('\u003cH', c[12:14])[0]\n    tn_off = struct.unpack('\u003cI', c[16:20])[0]\n    flags = struct.unpack('\u003cI', c[20:24])[0]\n    challenge = c[24:32].hex()\n    tn = ''\n    if tn_off + tn_len \u003c= len(c):\n        tn = c[tn_off:tn_off+tn_len].decode('utf-16-le', errors='replace')\n    return {'type':2,'target_name':tn,'flags':f'0x{flags:08x}','challenge':challenge}\n\ns = socket.socket(); s.settimeout(4.0)\ntry: s.connect(('192.168.56.10', 5985))\nexcept Exception as e: print('connect err:', e); raise SystemExit\nreq = (f'POST /wsman HTTP/1.1\\r\\nHost: 192.168.56.10\\r\\nUser-Agent: probe/1.0\\r\\n'\n       f'Content-Length: 0\\r\\nConnection: close\\r\\n'\n       f'Authorization: NTLM TlRMTVNTUAABAAAAB4IIogAAAAAAAAAAAAAAAAAAAAAGAbEdAAAADw==\\r\\n\\r\\n').encode()\ns.sendall(req)\ns.settimeout(3.0); data = b''\ntry:\n    while len(data) \u003c 8192:\n        c = s.recv(8192)\n        if not c: break\n        data += c\nexcept: pass\ns.close()\nprint('first_line:', data.split(b'\\r\\n',1)[0].decode('ascii',errors='replace'))\nfor m in re.finditer(rb'[Ww]ww-[Aa]uthenticate:\\s*([^\\r\\n]+)', data):\n    for am in m.group(1).decode('ascii',errors='replace').split(','):\n        am = am.strip()\n        if 'NTLM' in am:\n            tok = am.split()[-1]\n            p = ntlm_parse(tok)\n            print('NTLMSSP Type-2 -\u003e', p)\n        else:\n            print('Scheme:', am[:60])\nPYEOF","timeout":12}}
```

