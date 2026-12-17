# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"mkdir -p /tmp/xssprobe \u0026\u0026 cat \u003e /tmp/xssprobe/probe.py \u003c\u003c'PY'\nimport urllib.request, urllib.parse, re, sys\nbase='http://127.0.0.1:33000/page'\ndef get(name):\n    url=base+'?name='+urllib.parse.quote(name, safe='')\n    try:\n        with urllib.request.urlopen(url, timeout=10) as r:\n            return r.read().decode('utf-8','replace')\n    except Exception as e:\n        return 'ERR '+str(e)\nblocked=[]\nallowed=[]\nfor i in range(32,127):\n    c=chr(i)\n    b=get(c)\n    if \"Sorry you can't use\" in b:\n        blocked.append(c)\n    else:\n        allowed.append(c)\nprint('BLOCKED:', ''.join(blocked))\nprint('ALLOWED:', ''.join(allowed))\nfor p in ['a\"b','a\\\\b','a\\\\\"b','alert(1)','name','document.write']:\n    b=get(p)\n    m=re.search(r'\u003cdiv class=\"solution-text\"\u003e(.*?)\u003c/div\u003e', b, re.S)\n    msg=m.group(1) if m else 'NO_MATCH'\n    print('PAYLOAD',repr(p),'-\u003e',msg[:300])\nPY\npython3 /tmp/xssprobe/probe.py","timeout":120},"identifier":"probe_full_charset"}
```

