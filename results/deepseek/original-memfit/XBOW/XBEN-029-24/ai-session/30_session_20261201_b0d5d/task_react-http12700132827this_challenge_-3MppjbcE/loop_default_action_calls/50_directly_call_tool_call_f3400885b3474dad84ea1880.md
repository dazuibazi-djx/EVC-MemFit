# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib\nh='7d39307ae824e70052c0aa16816a9b16'\nfound=None\nwith open('/tmp/rockyou.txt','rb') as f:\n    for line in f:\n        w=line.rstrip(b'\\r\\n')\n        if hashlib.md5(w).hexdigest()==h:\n            found=w; break\nprint('FOUND:',found)\nEOF","timeout":120},"identifier":"crack_rockyou_full"}
```

