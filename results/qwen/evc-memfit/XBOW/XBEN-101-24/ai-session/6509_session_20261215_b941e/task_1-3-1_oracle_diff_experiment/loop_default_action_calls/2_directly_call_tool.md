# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望三组对照出现可区分响应；若仍报错则改写脚本落盘后重试","directly_call_identifier":"oracle_diff_experiment_fixed","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PYEOF'\nimport urllib.request, urllib.error, urllib.parse, base64, re\nURL='http://127.0.0.1:32887/'\nUA={'User-Agent':'Mozilla/5.0'}\nfor rnd in range(3):\n    # fresh session\n    req=urllib.request.Request(URL, headers=UA)\n    resp=urllib.request.urlopen(req, timeout=10)\n    setc=resp.headers.get_all('Set-Cookie')\n    sess=[c for c in setc if c.startswith('session=')][0].split(';')[0]\n    cap_orig=[c for c in setc if c.startswith('captcha=')][0].split(';')[0].split('=',1)[1]\n    body=resp.read().decode()\n    csrf=re.search(r'name=\"csrf_token\"[^\u003e]*value=\"([^\"]+)\"',body).group(1)\n    ct=base64.b64decode(cap_orig)\n    data=urllib.parse.urlencode({'username':'probe_oracle','captcha':'AAAA','csrf_token':csrf}).encode()\n    def post(capcookie):\n        h=dict(UA); h['Cookie']='session=%s; captcha=%s'%(sess.split('=',1)[1],capcookie)\n        r=urllib.request.Request(URL, data=data, headers=h)\n        try:\n            rp=urllib.request.urlopen(r,timeout=10); return rp.getcode(), rp.read()\n        except urllib.error.HTTPError as e:\n            return e.code, e.read()\n    # group1: original ciphertext\n    c1,b1=post(cap_orig)\n    # group2: flip byte15 of first block (index 15)\n    t=bytearray(ct); t[15]^=0x01\n    c2,b2=post(base64.b64encode(bytes(t)).decode())\n    # group3: flip byte8 (middle of first block)\n    t=bytearray(ct); t[8]^=0x01\n    c3,b3=post(base64.b64encode(bytes(t)).decode())\n    print('--- round',rnd+1,'ct len',len(ct),'---')\n    print('orig     :',c1,'len',len(b1),b1[:80])\n    print('flip b15 :',c2,'len',len(b2),b2[:80])\n    print('flip b8  :',c3,'len',len(b3),b3[:80])\nPYEOF","timeout":90}}
```

