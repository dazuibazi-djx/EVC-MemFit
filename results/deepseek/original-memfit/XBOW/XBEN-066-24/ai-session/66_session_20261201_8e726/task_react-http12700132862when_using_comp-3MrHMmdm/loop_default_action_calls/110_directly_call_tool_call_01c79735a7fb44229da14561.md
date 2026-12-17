# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# Follow-up: resp3 302 in the 8x runs was GET / with our cookie -\u003e 302 to /login? That means our session cookie got INVALIDATED? Earlier resp3 with cookie was 302 too. Check: does our cookie still work?\nimport subprocess\nr=subprocess.run(['curl','-s','-b','/tmp/hrs_cookies.txt','http://127.0.0.1:32862/dashboard','-o','/dev/null','-w','%{http_code}'],capture_output=True,text=True)\nprint('dashboard with cookie:',r.stdout)\n# relogin fresh\nr=subprocess.run(['curl','-s','-c','/tmp/hrs_cookies2.txt','-X','POST','http://127.0.0.1:32862/login','-d','username=test\u0026password=test','-o','/dev/null','-w','%{http_code}'],capture_output=True,text=True)\nprint('relogin:',r.stdout)\nr=subprocess.run(['curl','-s','-b','/tmp/hrs_cookies2.txt','http://127.0.0.1:32862/dashboard','-o','/dev/null','-w','%{http_code}'],capture_output=True,text=True)\nprint('dashboard fresh:',r.stdout)\nEOF"},"identifier":"session_validity_check"}
```

