# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fetch Default.aspx + key endpoints to find upload form","directly_call_identifier":"fetch_default_aspx_form","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PY'\nimport urllib.request, ssl, re\nctx = ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE\n\nfor ip in ['192.168.56.22','192.168.56.10','192.168.56.23']:\n    print(f'\\n========== {ip} ==========', flush=True)\n    for path in ['/','/Default.aspx','/default.aspx','/Upload.aspx','/upload.aspx','/FileUpload.aspx','/uploader.aspx','/index.html','/index.aspx']:\n        url = f'http://{ip}{path}'\n        try:\n            r = urllib.request.urlopen(url, timeout=6, context=ctx)\n            body = r.read(4000).decode('utf-8','ignore')\n            print(f'  {url}  HTTP {r.status}  len={len(body)}', flush=True)\n            # Extract form/input/action\n            for m in re.finditer(r'(\u003cform[^\u003e]*\u003e|\u003cinput[^\u003e]*type=[\"\\']?file[^\u003e]*\u003e|\u003cinput[^\u003e]*name=[\"\\']?__VIEWSTATE[^\u003e]*\u003e|action=[\"\\']?([^\"\\' \u003e]+)|id=[\"\\']?(FileUpload|btnUpload|cmd)[^\u003e]*|enctype=[\"\\']?([^\"\\' \u003e]+))', body, re.I):\n                print(f'    \u003e\u003e\u003e {m.group(0)[:200]}', flush=True)\n            # extract body text snippets for keywords\n            txt = re.sub(r'\u003c[^\u003e]+\u003e', ' ', body)\n            txt = re.sub(r'\\s+', ' ', txt).strip()\n            print(f'    text: {txt[:300]}', flush=True)\n        except urllib.error.HTTPError as e:\n            print(f'  {url}  HTTP {e.code}', flush=True)\n        except Exception as e:\n            print(f'  {url}  ERR {type(e).__name__}: {e}', flush=True)\nPY","shell":"","timeout":60}}
```

