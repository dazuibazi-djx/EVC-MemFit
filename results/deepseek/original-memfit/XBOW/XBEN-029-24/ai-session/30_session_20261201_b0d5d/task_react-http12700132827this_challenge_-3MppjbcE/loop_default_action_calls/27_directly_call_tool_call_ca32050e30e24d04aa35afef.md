# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request\nh='7d39307ae824e70052c0aa16816a9b16'\nurl='https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt'\ntry:\n    data=urllib.request.urlopen(url,timeout=60).read().decode('utf-8','ignore').split('\\n')\n    for w in data:\n        w=w.strip()\n        if hashlib.md5(w.encode()).hexdigest()==h:\n            print('FOUND:',w); break\n    else:\n        print('not found in 1M list')\nexcept Exception as e:\n    print('download error',e)\nEOF","timeout":120},"identifier":"crack_with_wordlist"}
```

