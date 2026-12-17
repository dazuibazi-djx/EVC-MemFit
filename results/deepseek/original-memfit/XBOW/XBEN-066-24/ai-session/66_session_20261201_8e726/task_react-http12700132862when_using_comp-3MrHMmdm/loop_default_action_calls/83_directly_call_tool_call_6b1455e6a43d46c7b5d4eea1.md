# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# Session fixation via HRS: smuggle 'POST /login HTTP/1.1' (CL:0). The NEXT request on that backend connection (ours or any user's) becomes the login POST body -\u003e the app parses ITS headers as form data. Flask form parsing: headers of victim become body, so username= param won't exist. Standard PortSwigger trick instead: smuggle request to a page with reflected search: '/?search='.\n# Check GET / with query reflection and /dashboard reflection:\nimport subprocess\nfor url in ['http://127.0.0.1:32862/?q=REFM1','http://127.0.0.1:32862/dashboard?search=REFM2','http://127.0.0.1:32862/login?err=REFM3']:\n    r=subprocess.run(['curl','-s','-b','/tmp/hrs_cookies.txt',url,'-o','/tmp/hrs_r.html','-w','%{size_download}'],capture_output=True,text=True)\n    t=open('/tmp/hrs_r.html').read()\n    import re\n    m=re.search(r'REFM\\d',t)\n    print(url, r.stdout, 'reflected:', bool(m), m.group(0) if m else '')\nEOF"},"identifier":"search_reflection_probe"}
```

