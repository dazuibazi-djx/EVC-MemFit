# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request\nh='7d39307ae824e70052c0aa16816a9b16'\nurls=[\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10k-most-common.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt',\n]\nfound=None\nfor u in urls:\n    try:\n        data=urllib.request.urlopen(u,timeout=60).read().decode('utf-8','ignore').split('\\n')\n        print(u,'lines',len(data))\n        for w in data:\n            w=w.strip()\n            if w and hashlib.md5(w.encode()).hexdigest()==h:\n                found=w; break\n        if found: break\n    except Exception as e:\n        print(u,'error',e)\nprint('FOUND:',found)\nEOF","timeout":180},"identifier":"crack_wordlist2"}
```

