# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls /usr/share/wordlists/ 2\u003e/dev/null; ls /usr/share/wordlists/rockyou.txt 2\u003e/dev/null; ls /usr/share/hashcraft 2\u003e/dev/null; which hashcat john 2\u003e/dev/null; echo ---; python3 - \u003c\u003c'EOF'\nimport hashlib\nh='7d39307ae824e70052c0aa16816a9b16'\n# try md5 of 'admin'+salt variants and double md5\nbase='admin'\nfor name,f in [('md5',hashlib.md5),('md5x2',None),('sha1',hashlib.sha1)]:\n    pass\nimport itertools\n# quick check common transforms of admin\nfor v in ['admin','ADMIN','Admin','4dmin','adm1n','admin!','admin.','password']:\n    if hashlib.md5(v.encode()).hexdigest()==h: print('md5',v)\n    if hashlib.sha1(v.encode()).hexdigest()==h: print('sha1',v)\nprint('done')\nEOF"},"identifier":"check_wordlists_tools"}
```

