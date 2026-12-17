# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request\nh='7d39307ae824e70052c0aa16816a9b16'\nurls=[\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/best1050.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10k-most-common.txt',\n]\nfor u in urls:\n    try:\n        req=urllib.request.Request(u,headers={'User-Agent':'Mozilla/5.0'})\n        data=urllib.request.urlopen(req,timeout=60).read().decode('utf-8','ignore')\n        ws=[w.strip() for w in data.split('\\n')]\n        print(u,'lines',len(ws))\n        for w in ws:\n            if w and hashlib.md5(w.encode()).hexdigest()==h:\n                print('FOUND:',w); raise SystemExit\n    except SystemExit:\n        break\n    except Exception as e:\n        print(u,'ERR',str(e)[:80])\nEOF","timeout":180},"identifier":"crack_multi_lists"}
```

