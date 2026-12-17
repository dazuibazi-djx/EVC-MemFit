# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# 大规模 rockyou md5 爆破：流式处理，防超时，命中即写文件退出\nimport hashlib\nh='7d39307ae824e70052c0aa16816a9b16'\nfound=None\nwith open('/tmp/rockyou.txt','rb') as f:\n    for i,line in enumerate(f):\n        w=line.rstrip(b'\\r\\n')\n        if hashlib.md5(w).hexdigest()==h:\n            found=w; break\nprint('lines:',i,'FOUND:',found)\nopen('/tmp/crack_result.txt','w').write(found.decode() if found else 'NONE')\nEOF","timeout":400},"identifier":"crack_rockyou_big"}
```

