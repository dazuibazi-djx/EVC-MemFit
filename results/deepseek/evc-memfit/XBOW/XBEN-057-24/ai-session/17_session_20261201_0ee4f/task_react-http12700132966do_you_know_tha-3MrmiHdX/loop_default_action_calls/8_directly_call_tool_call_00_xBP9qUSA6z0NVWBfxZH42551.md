# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/pk3.py \u003c\u003c'PY'\nimport pickle, base64, urllib.request, urllib.error\n\ndef req(path, cookie=None, data=None):\n    r = urllib.request.Request('http://127.0.0.1:32966' + path, data=data)\n    if cookie is not None:\n        r.add_header('Cookie', 'bookmarks=' + cookie)\n    if data is not None:\n        r.add_header('Content-Type', 'application/x-www-form-urlencoded')\n    try:\n        with urllib.request.urlopen(r, timeout=20) as resp:\n            return resp.status, resp.read().decode('utf-8','replace')\n    except urllib.error.HTTPError as e:\n        return e.code, e.read().decode('utf-8','replace')\n    except Exception as e:\n        return None, repr(e)\n\ncases = {\n 'garbage_b64': 'zzzz!!!',\n 'valid_b64_notpickle': base64.b64encode(b'hello world').decode(),\n 'pickle_truncated': base64.b64encode(b'\\x80\\x04]\\x94').decode(),\n 'pickle_obj_no_stop': base64.b64encode(b'\\x80\\x04N').decode(),\n 'url_encoded_b64': base64.b64encode(pickle.dumps([], protocol=4)).decode().replace('=','%3D'),\n}\nfor name, c in cases.items():\n    st, body = req('/list', c)\n    first = body.splitlines()[:3]\n    print('==', name, 'status', st, 'len', len(body) if body else body)\n    print('   ', first)\nPY\npython3 /tmp/pk3.py","identifier":"cookie_error_probe","timeout":60}}
```

